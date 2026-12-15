package pgstorage

import (
	"context"

	"github.com/DOBROV1K/ticketflow/catalog/internal/models"
	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/pkg/errors"
)

func (storage *PGstorage) GetHallByID(ctx context.Context, id int64) (*models.HallInfo, error) {
	query := squirrel.Select("id", "name", "address").From(hallsTable).
		Where(squirrel.Eq{"id": id}).PlaceholderFormat(squirrel.Dollar)
	queryText, args, err := query.ToSql()
	if err != nil {
		return nil, errors.Wrap(err, "build hall query")
	}

	var hall models.HallInfo
	err = storage.db.QueryRow(ctx, queryText, args...).Scan(&hall.ID, &hall.Name, &hall.Address)
	if err != nil {
		return nil, errors.Wrap(err, "get hall")
	}

	return &hall, nil
}

func (storage *PGstorage) GetSeatsByHallID(ctx context.Context, hallID int64) ([]*models.SeatInfo, error) {
	query := squirrel.Select("id", "hall_id", "row_number", "seat_number").From(seatsTable).
		Where(squirrel.Eq{"hall_id": hallID}).OrderBy("row_number", "seat_number").
		PlaceholderFormat(squirrel.Dollar)
	queryText, args, err := query.ToSql()
	if err != nil {
		return nil, errors.Wrap(err, "build seats query")
	}

	rows, err := storage.db.Query(ctx, queryText, args...)
	if err != nil {
		return nil, errors.Wrap(err, "get seats")
	}

	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (*models.SeatInfo, error) {
		var seat models.SeatInfo
		err := row.Scan(&seat.ID, &seat.HallID, &seat.Row, &seat.Number)
		return &seat, err
	})
}

func selectEvents() squirrel.SelectBuilder {
	return squirrel.Select("id", "name", "description", "hall_id", "start_time", "price", "status").
		From(eventsTable).PlaceholderFormat(squirrel.Dollar)
}

func scanEvent(row pgx.Row) (*models.EventInfo, error) {
	var event models.EventInfo
	err := row.Scan(&event.ID, &event.Name, &event.Description, &event.HallID,
		&event.StartTime, &event.Price, &event.Status)
	if err != nil {
		return nil, errors.Wrap(err, "read event")
	}

	return &event, nil
}

func (storage *PGstorage) GetEventByID(ctx context.Context, id int64) (*models.EventInfo, error) {
	queryText, args, err := selectEvents().Where(squirrel.Eq{"id": id}).ToSql()
	if err != nil {
		return nil, errors.Wrap(err, "build event query")
	}

	return scanEvent(storage.db.QueryRow(ctx, queryText, args...))
}

func (storage *PGstorage) GetEvents(ctx context.Context) ([]*models.EventInfo, error) {
	queryText, args, err := selectEvents().OrderBy("start_time", "id").ToSql()
	if err != nil {
		return nil, errors.Wrap(err, "build events query")
	}

	rows, err := storage.db.Query(ctx, queryText, args...)
	if err != nil {
		return nil, errors.Wrap(err, "get events")
	}

	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (*models.EventInfo, error) {
		return scanEvent(row)
	})
}
