package pgstorage

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PGstorage struct {
	db *pgxpool.Pool
}

func NewPGStorage(connString string) (*PGstorage, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	db, err := pgxpool.New(ctx, connString)
	if err != nil {
		return nil, fmt.Errorf("создание пула PostgreSQL: %w", err)
	}

	if err := db.Ping(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("подключение к PostgreSQL: %w", err)
	}

	storage := &PGstorage{db: db}
	if err := storage.initTables(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("создание таблиц Ticket: %w", err)
	}

	return storage, nil
}

func (s *PGstorage) Close() {
	s.db.Close()
}

func (s *PGstorage) initTables(ctx context.Context) error {
	const sql = `
 CREATE TABLE IF NOT EXISTS ticket_orders (
     order_id BIGINT PRIMARY KEY,
     payment_id BIGINT NOT NULL UNIQUE,
     user_id BIGINT NOT NULL,
     event_id BIGINT NOT NULL,
     seat_ids BIGINT[] NOT NULL,
     amount BIGINT NOT NULL CHECK (amount >= 0),
     paid_at TIMESTAMPTZ NOT NULL
 );
 CREATE TABLE IF NOT EXISTS tickets (
     id BIGSERIAL PRIMARY KEY,
     order_id BIGINT NOT NULL REFERENCES ticket_orders(order_id),
     event_id BIGINT NOT NULL,
     seat_id BIGINT NOT NULL,
     token TEXT NOT NULL UNIQUE,
     qr_code BYTEA NOT NULL,
     status TEXT NOT NULL DEFAULT 'ISSUED' CHECK (status IN ('ISSUED','USED')),
     issued_at TIMESTAMPTZ NOT NULL DEFAULT now(),
     used_at TIMESTAMPTZ,
     UNIQUE(order_id,seat_id),
     CONSTRAINT unique_event_seat UNIQUE(event_id,seat_id)
 );`
	_, err := s.db.Exec(ctx, sql)
	return err
}
