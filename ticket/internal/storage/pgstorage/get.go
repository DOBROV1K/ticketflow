package pgstorage

import (
	"context"
	"errors"

	"github.com/DOBROV1K/ticketflow/ticket/internal/models"
	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
)

func (s *PGstorage) GetTicketsByOrderID(ctx context.Context, orderID, userID int64) ([]*models.TicketInfo, error) {
	query, args, err := sqlBuilder.Select("t.id", "t.order_id", "o.user_id", "t.event_id", "t.seat_id", "t.status", "t.token", "t.qr_code", "t.issued_at").
		From("tickets t").Join("ticket_orders o ON o.order_id=t.order_id").
		Where(squirrel.Eq{"t.order_id": orderID, "o.user_id": userID}).OrderBy("t.seat_id").ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := s.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}

	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (*models.TicketInfo, error) {
		var t models.TicketInfo
		err := row.Scan(&t.ID, &t.OrderID, &t.UserID, &t.EventID, &t.SeatID, &t.Status, &t.Token, &t.QRCode, &t.IssuedAt)
		return &t, err
	})
}

func (s *PGstorage) GetTicketQR(ctx context.Context, id, userID int64) ([]byte, error) {
	query, args, err := sqlBuilder.Select("t.qr_code").From("tickets t").Join("ticket_orders o ON o.order_id=t.order_id").
		Where(squirrel.Eq{"t.id": id, "o.user_id": userID, "t.status": models.Issued}).ToSql()
	if err != nil {
		return nil, err
	}

	var data []byte
	err = s.db.QueryRow(ctx, query, args...).Scan(&data)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, models.ErrTicketInactive
	}

	return data, err
}
