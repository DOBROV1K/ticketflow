package pgstorage

import (
	"context"

	"github.com/DOBROV1K/ticketflow/booking/internal/models"
	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
)

var sqlBuilder = squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar)

// Блокировка действует только до конца транзакции. Проверяем лимит даже при потере ключей Redis.
func lockEvent(ctx context.Context, tx pgx.Tx, eventID int64) error {
	query, args, err := sqlBuilder.Select().Column("pg_advisory_xact_lock(?::bigint)", eventID).ToSql()
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, query, args...)
	return err
}

func (s *PGstorage) CreateOrder(ctx context.Context, order *models.OrderInfo, limit int) (int64, error) {
	if order.CheckSeats() != nil || order.Amount < 0 || order.LockToken == "" || order.ExpiresAt.IsZero() {
		return 0, models.ErrInvalidOrder
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	if err := lockEvent(ctx, tx, order.EventID); err != nil {
		return 0, err
	}

	query, args, err := sqlBuilder.Select().
		Column("count(*) FILTER (WHERE o.user_id = ?)", order.UserID).
		Column("count(*) FILTER (WHERE os.seat_id = ANY(?))", order.SeatIDs).
		From("orders o").Join("order_seats os ON os.order_id = o.id").
		Where(squirrel.Eq{"o.event_id": order.EventID}).
		Where("(o.status = 'PAID' OR (o.status = 'RESERVED' AND o.expires_at > clock_timestamp()))").ToSql()
	if err != nil {
		return 0, err
	}

	var count, taken int
	if err := tx.QueryRow(ctx, query, args...).Scan(&count, &taken); err != nil {
		return 0, err
	}

	if taken > 0 {
		return 0, models.ErrSeatTaken
	}

	if count+len(order.SeatIDs) > limit {
		return 0, models.ErrTicketLimit
	}

	query, args, err = sqlBuilder.Insert("orders").Columns("user_id", "event_id", "amount", "lock_token", "expires_at").
		Values(order.UserID, order.EventID, order.Amount, order.LockToken, order.ExpiresAt).
		Suffix("RETURNING id, expires_at > clock_timestamp()").ToSql()
	if err != nil {
		return 0, err
	}

	var id int64
	var active bool
	if err := tx.QueryRow(ctx, query, args...).Scan(&id, &active); err != nil {
		return 0, err
	}

	if !active {
		return 0, models.ErrOrderInactive
	}

	seats := sqlBuilder.Insert("order_seats").Columns("order_id", "seat_id")

	for _, seatID := range order.SeatIDs {
		seats = seats.Values(id, seatID)
	}

	query, args, err = seats.ToSql()
	if err != nil {
		return 0, err
	}

	if _, err := tx.Exec(ctx, query, args...); err != nil {
		return 0, err
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}

	return id, nil
}
