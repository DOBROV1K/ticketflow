package pgstorage

import (
	"context"
	"errors"
	"slices"

	"github.com/DOBROV1K/ticketflow/ticket/internal/models"
	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgconn"
)

var sqlBuilder = squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar)

// Фиксируем весь заказ одной транзакцией. Повтор Kafka сохраняет исходные QR-коды и статусы.
func (s *PGstorage) CreateTickets(ctx context.Context, o *models.OrderPaid, tickets []*models.TicketInfo) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	seats := slices.Clone(o.SeatIDs)
	slices.Sort(seats)
	query, args, err := sqlBuilder.Insert("ticket_orders").
		Columns("order_id", "payment_id", "user_id", "event_id", "seat_ids", "amount", "paid_at").
		Values(o.OrderID, o.PaymentID, o.UserID, o.EventID, seats, o.Amount, o.PaidAt).
		Suffix("ON CONFLICT DO NOTHING").ToSql()
	if err != nil {
		return err
	}

	result, err := tx.Exec(ctx, query, args...)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		query, args, err = sqlBuilder.Select("count(*)").From("ticket_orders").
			Where(squirrel.Eq{"order_id": o.OrderID, "payment_id": o.PaymentID, "event_id": o.EventID, "user_id": o.UserID, "amount": o.Amount}).
			Where("seat_ids = ? AND paid_at = ?", seats, o.PaidAt).ToSql()
		if err != nil {
			return err
		}

		var matches int
		if err := tx.QueryRow(ctx, query, args...).Scan(&matches); err != nil {
			return err
		}

		if matches != 1 {
			return models.ErrConflict
		}

		return nil
	}

	insert := sqlBuilder.Insert("tickets").Columns("order_id", "event_id", "seat_id", "token", "qr_code")

	for _, ticket := range tickets {
		insert = insert.Values(o.OrderID, o.EventID, ticket.SeatID, ticket.Token, ticket.QRCode)
	}

	query, args, err = insert.ToSql()
	if err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, query, args...); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.ConstraintName == "unique_event_seat" {
			return models.ErrConflict
		}

		return err
	}

	return tx.Commit(ctx)
}
