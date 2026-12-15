package pgstorage

import (
	"context"
	"testing"
	"time"

	"github.com/DOBROV1K/ticketflow/catalog/internal/models"
	"github.com/DOBROV1K/ticketflow/catalog/internal/services/catalogService"
	"github.com/stretchr/testify/require"
)

func TestCatalogServiceWithPostgres(t *testing.T) {
	ctx := context.Background()
	service := catalogService.NewCatalogService(testStorage(t), 1, 50)

	hallID, err := service.CreateHall(ctx, &models.HallInfo{Name: "Большой зал", Address: "Мира, 10"})
	require.NoError(t, err)
	require.Positive(t, hallID)
	hall, err := service.GetHallByID(ctx, hallID)
	require.NoError(t, err)
	require.Equal(t, "Большой зал", hall.Name)
	err = service.CreateSeats(ctx, []*models.SeatInfo{{HallID: hallID, Row: 1, Number: 5}})
	require.NoError(t, err)

	eventID, err := service.CreateEvent(ctx, &models.EventInfo{
		Name: "Концерт", HallID: hallID, StartTime: time.Now().Add(24 * time.Hour),
		Price: 120000, Status: "DRAFT",
	})
	require.NoError(t, err)
	require.Positive(t, eventID)
	seats, err := service.GetSeatsByEventID(ctx, eventID)
	require.NoError(t, err)
	require.Len(t, seats, 1)
	require.Equal(t, int64(5), seats[0].Number)

	event, err := service.GetEventByID(ctx, eventID)
	require.NoError(t, err)
	event.Price = 130000
	require.NoError(t, service.UpdateEvent(ctx, event))
	events, err := service.GetEvents(ctx)
	require.NoError(t, err)
	require.Len(t, events, 1)
	require.Equal(t, eventID, events[0].ID)
	require.Equal(t, int64(130000), events[0].Price)
}
