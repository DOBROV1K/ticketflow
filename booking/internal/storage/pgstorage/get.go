package pgstorage

import (
	"context"

	"github.com/DOBROV1K/ticketflow/booking/internal/models"
	"github.com/Masterminds/squirrel"
)

func (s *PGstorage) GetOrderByID(ctx context.Context, id int64) (*models.OrderInfo, error) {
	query, args, err := sqlBuilder.Select("o.id", "o.user_id", "o.event_id", "o.amount", "o.lock_token", "o.created_at", "o.expires_at",
		"CASE WHEN o.status='RESERVED' AND o.expires_at <= now() THEN 'EXPIRED' ELSE o.status END",
		"array_agg(os.seat_id ORDER BY os.seat_id)").
		From("orders o").Join("order_seats os ON os.order_id=o.id").Where(squirrel.Eq{"o.id": id}).GroupBy("o.id").ToSql()
	if err != nil {
		return nil, err
	}

	var o models.OrderInfo
	err = s.db.QueryRow(ctx, query, args...).Scan(&o.ID, &o.UserID, &o.EventID, &o.Amount, &o.LockToken, &o.CreatedAt, &o.ExpiresAt, &o.Status, &o.SeatIDs)
	if err != nil {
		return nil, err
	}

	return &o, nil
}

func (s *PGstorage) GetPaymentByOrderID(ctx context.Context, id int64) (*models.PaymentInfo, error) {
	query, args, err := sqlBuilder.Select("id", "order_id", "amount", "paid_at", "published").From("payments").Where(squirrel.Eq{"order_id": id}).ToSql()
	if err != nil {
		return nil, err
	}

	var p models.PaymentInfo
	err = s.db.QueryRow(ctx, query, args...).Scan(&p.ID, &p.OrderID, &p.Amount, &p.PaidAt, &p.Published)
	if err != nil {
		return nil, err
	}

	return &p, nil
}
