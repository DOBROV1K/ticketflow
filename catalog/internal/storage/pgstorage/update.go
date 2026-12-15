package pgstorage

import (
	"context"

	"github.com/DOBROV1K/ticketflow/catalog/internal/models"
	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/pkg/errors"
)

func (storage *PGstorage) UpdateEvent(ctx context.Context, event *models.EventInfo) error {
	query := squirrel.Update(eventsTable).
		Set("name", event.Name).
		Set("description", event.Description).
		Set("hall_id", event.HallID).
		Set("start_time", event.StartTime).
		Set("price", event.Price).
		Set("status", event.Status).
		Where(squirrel.Eq{"id": event.ID}).
		PlaceholderFormat(squirrel.Dollar)

	queryText, args, err := query.ToSql()
	if err != nil {
		return errors.Wrap(err, "build event update")
	}

	result, err := storage.db.Exec(ctx, queryText, args...)
	if err != nil {
		return errors.Wrap(err, "update event")
	}

	if result.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}
