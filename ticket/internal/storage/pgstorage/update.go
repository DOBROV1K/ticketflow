package pgstorage

import (
	"context"

	"github.com/DOBROV1K/ticketflow/ticket/internal/models"
	"github.com/Masterminds/squirrel"
)

func (s *PGstorage) UseTicket(ctx context.Context, eventID int64, token string) error {
	query, args, err := sqlBuilder.Update("tickets").Set("status", models.Used).Set("used_at", squirrel.Expr("now()")).
		Where(squirrel.Eq{"event_id": eventID, "token": token, "status": models.Issued}).ToSql()
	if err != nil {
		return err
	}

	res, err := s.db.Exec(ctx, query, args...)
	if err != nil {
		return err
	}

	if res.RowsAffected() == 0 {
		return models.ErrTicketInactive
	}

	return nil
}
