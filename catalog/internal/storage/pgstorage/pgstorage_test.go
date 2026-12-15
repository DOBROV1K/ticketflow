package pgstorage

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/DOBROV1K/ticketflow/catalog/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/require"
)

// Для каждого запуска создаём отдельную схему, не затрагивая таблицы приложения.
func testStorage(t *testing.T) *PGstorage {
	t.Helper()
	dsn := os.Getenv("CATALOG_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set CATALOG_TEST_DATABASE_URL to run PostgreSQL integration tests")
	}
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, dsn)
	require.NoError(t, err)
	t.Cleanup(func() { conn.Close(ctx) })

	schema := fmt.Sprintf("catalog_test_%d", time.Now().UnixNano())
	quoted := pgx.Identifier{schema}.Sanitize()
	_, err = conn.Exec(ctx, "CREATE SCHEMA "+quoted)
	require.NoError(t, err)
	t.Cleanup(func() {
		_, err := conn.Exec(ctx, "DROP SCHEMA "+quoted+" CASCADE")
		require.NoError(t, err)
	})

	address, err := url.Parse(dsn)
	require.NoError(t, err)
	params := address.Query()
	params.Set("search_path", schema)
	address.RawQuery = params.Encode()
	storage, err := NewPGStorage(address.String())
	require.NoError(t, err)
	t.Cleanup(storage.Close)
	require.NoError(t, storage.initTables(), "restarting Catalog should preserve the schema")
	return storage
}

func requireSQLState(t *testing.T, err error, code string) {
	t.Helper()
	var pgErr *pgconn.PgError
	require.ErrorAs(t, err, &pgErr)
	require.Equal(t, code, pgErr.Code)
}

func TestCatalogStorage(t *testing.T) {
	storage := testStorage(t)
	ctx := context.Background()
	hall := &models.HallInfo{Name: "Большой зал", Address: "ул. Мира, 10"}
	hallID, err := storage.CreateHall(ctx, hall)
	require.NoError(t, err)
	require.Positive(t, hallID)
	hall.ID = hallID
	saved, err := storage.GetHallByID(ctx, hallID)
	require.NoError(t, err)
	require.Equal(t, hall, saved)
	_, err = storage.GetHallByID(ctx, -1)
	require.ErrorIs(t, err, pgx.ErrNoRows)

	t.Run("seats", func(t *testing.T) {
		otherID, err := storage.CreateHall(ctx, &models.HallInfo{Name: "Малый зал", Address: hall.Address})
		require.NoError(t, err)
		require.NoError(t, storage.CreateSeats(ctx, nil))
		require.NoError(t, storage.CreateSeats(ctx, []*models.SeatInfo{
			{HallID: hallID, Row: 2, Number: 1},
			{HallID: hallID, Row: 1, Number: 2},
			{HallID: hallID, Row: 1, Number: 1},
			{HallID: otherID, Row: 1, Number: 1},
		}))
		err = storage.CreateSeats(ctx, []*models.SeatInfo{
			{HallID: hallID, Row: 3, Number: 1},
			{HallID: hallID, Row: 1, Number: 1},
		})
		requireSQLState(t, err, "23505")
		seats, err := storage.GetSeatsByHallID(ctx, hallID)
		require.NoError(t, err)
		require.Len(t, seats, 3, "the failed batch must not add row 3")
		for i, position := range [][2]int64{{1, 1}, {1, 2}, {2, 1}} {
			require.Positive(t, seats[i].ID)
			require.Equal(t, hallID, seats[i].HallID)
			require.Equal(t, position, [2]int64{seats[i].Row, seats[i].Number})
		}
		err = storage.CreateSeats(ctx, []*models.SeatInfo{{HallID: -1, Row: 1, Number: 1}})
		requireSQLState(t, err, "23503")
		err = storage.CreateSeats(ctx, []*models.SeatInfo{{HallID: hallID, Row: 0, Number: 1}})
		requireSQLState(t, err, "23514")
	})

	t.Run("events", func(t *testing.T) {
		events, err := storage.GetEvents(ctx)
		require.NoError(t, err)
		require.Empty(t, events)
		start := time.Date(2030, 3, 5, 19, 0, 0, 0, time.FixedZone("UTC+5", 5*3600))
		event := &models.EventInfo{Name: "Концерт", Description: "Джаз", HallID: hallID,
			StartTime: start, Price: 150000, Status: "DRAFT"}
		id, err := storage.CreateEvent(ctx, event)
		require.NoError(t, err)
		require.Positive(t, id)
		stored, err := storage.GetEventByID(ctx, id)
		require.NoError(t, err)
		require.Equal(t, id, stored.ID)
		require.Equal(t, event.HallID, stored.HallID)
		require.Equal(t, event.Name, stored.Name)
		require.Equal(t, event.Description, stored.Description)
		require.Equal(t, event.Price, stored.Price)
		require.Equal(t, event.Status, stored.Status)
		require.True(t, start.Equal(stored.StartTime))

		stored.Name = "Джазовый вечер"
		stored.Price = 0
		stored.Status = "PUBLISHED"
		require.NoError(t, storage.UpdateEvent(ctx, stored))
		event.StartTime = start.Add(-time.Hour)
		earlierID, err := storage.CreateEvent(ctx, event)
		require.NoError(t, err)
		events, err = storage.GetEvents(ctx)
		require.NoError(t, err)
		require.Len(t, events, 2)
		require.Equal(t, earlierID, events[0].ID)
		require.Equal(t, stored, events[1])

		_, err = storage.GetEventByID(ctx, -1)
		require.ErrorIs(t, err, pgx.ErrNoRows)
		stored.ID = -1
		require.ErrorIs(t, storage.UpdateEvent(ctx, stored), pgx.ErrNoRows)
		event.Price = -1
		_, err = storage.CreateEvent(ctx, event)
		requireSQLState(t, err, "23514")
		event.Price = 100
		event.HallID = -1
		_, err = storage.CreateEvent(ctx, event)
		requireSQLState(t, err, "23503")
	})
}
