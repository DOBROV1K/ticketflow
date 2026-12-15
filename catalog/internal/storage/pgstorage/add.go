package pgstorage

import (
	"context"

	"github.com/DOBROV1K/ticketflow/catalog/internal/models"
	"github.com/Masterminds/squirrel"
	"github.com/pkg/errors"
)

func (storage *PGstorage) CreateHall(ctx context.Context, hall *models.HallInfo) (int64, error) {
	query := squirrel.Insert(hallsTable).
		Columns("name", "address").
		Values(hall.Name, hall.Address)
	queryText, args, err := query.Suffix("RETURNING id").PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		return 0, errors.Wrap(err, "build hall insert")
	}

	var id int64
	if err := storage.db.QueryRow(ctx, queryText, args...).Scan(&id); err != nil {
		return 0, errors.Wrap(err, "insert hall and return id")
	}

	return id, nil
}

func (storage *PGstorage) CreateEvent(ctx context.Context, event *models.EventInfo) (int64, error) {
	query := squirrel.Insert(eventsTable).
		Columns("name", "description", "hall_id", "start_time", "price", "status").
		Values(event.Name, event.Description, event.HallID, event.StartTime, event.Price, event.Status)
	queryText, args, err := query.Suffix("RETURNING id").PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		return 0, errors.Wrap(err, "build event insert")
	}

	var id int64
	if err := storage.db.QueryRow(ctx, queryText, args...).Scan(&id); err != nil {
		return 0, errors.Wrap(err, "insert event and return id")
	}

	return id, nil
}

// Один INSERT сохраняет всю схему мест или отклоняет её целиком.
func (storage *PGstorage) CreateSeats(ctx context.Context, seats []*models.SeatInfo) error {
	if len(seats) == 0 {
		return nil
	}

	query := squirrel.Insert(seatsTable).
		Columns("hall_id", "row_number", "seat_number").
		PlaceholderFormat(squirrel.Dollar)

	for _, seat := range seats {
		query = query.Values(seat.HallID, seat.Row, seat.Number)
	}

	queryText, args, err := query.ToSql()
	if err != nil {
		return errors.Wrap(err, "build seats insert")
	}

	_, err = storage.db.Exec(ctx, queryText, args...)
	return errors.Wrap(err, "create seats")
}
