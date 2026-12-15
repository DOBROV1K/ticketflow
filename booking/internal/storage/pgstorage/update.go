package pgstorage

import (
	"context"
	"errors"

	"github.com/DOBROV1K/ticketflow/booking/internal/models"
	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
)

func (s *PGstorage) CancelOrder(ctx context.Context, id, userID int64) error {
	query, args, err := sqlBuilder.Update("orders").Set("status", models.Cancelled).
		Where(squirrel.Eq{"id": id, "user_id": userID, "status": models.Reserved}).Where("expires_at > clock_timestamp()").ToSql()
	if err != nil {
		return err
	}

	result, err := s.db.Exec(ctx, query, args...)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return models.ErrOrderInactive
	}

	return nil
}

// Сумму берём из заказа. Статус и платёж сохраняются вместе.
func (s *PGstorage) PayOrder(ctx context.Context, id, userID int64) (*models.PaymentInfo, error) {
	order, err := s.GetOrderByID(ctx, id)
	if err != nil {
		return nil, err
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	if err := lockEvent(ctx, tx, order.EventID); err != nil {
		return nil, err
	}

	query, args, err := sqlBuilder.Update("orders").Set("status", models.Paid).
		Where(squirrel.Eq{"id": id, "user_id": userID, "status": models.Reserved}).Where("expires_at > clock_timestamp()").Suffix("RETURNING amount").ToSql()
	if err != nil {
		return nil, err
	}

	p := &models.PaymentInfo{OrderID: id}
	err = tx.QueryRow(ctx, query, args...).Scan(&p.Amount)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, models.ErrOrderInactive
	}
	if err != nil {
		return nil, err
	}

	query, args, err = sqlBuilder.Insert("payments").Columns("order_id", "amount").Values(id, p.Amount).Suffix("RETURNING id, paid_at").ToSql()
	if err != nil {
		return nil, err
	}

	if err := tx.QueryRow(ctx, query, args...).Scan(&p.ID, &p.PaidAt); err != nil {
		return nil, err
	}

	return p, tx.Commit(ctx)
}

// Вызываем только после подтверждения Kafka.
func (s *PGstorage) MarkPublished(ctx context.Context, id int64) error {
	query, args, err := sqlBuilder.Update("payments").Set("published", true).Where(squirrel.Eq{"order_id": id}).ToSql()
	if err != nil {
		return err
	}

	result, err := s.db.Exec(ctx, query, args...)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}
