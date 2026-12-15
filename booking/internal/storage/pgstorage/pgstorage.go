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
		return nil, fmt.Errorf("создание таблиц Booking: %w", err)
	}

	return storage, nil
}

func (s *PGstorage) Close() {
	s.db.Close()
}

func (s *PGstorage) initTables(ctx context.Context) error {
	const sql = `
 CREATE TABLE IF NOT EXISTS orders (
 id BIGSERIAL PRIMARY KEY,
 user_id BIGINT NOT NULL CHECK(user_id>0),
 event_id BIGINT NOT NULL CHECK(event_id>0),
 amount BIGINT NOT NULL CHECK(amount>=0),
 status TEXT NOT NULL DEFAULT 'RESERVED' CHECK(status IN ('RESERVED','PAID','CANCELLED')),
 lock_token TEXT NOT NULL UNIQUE,
 created_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
 expires_at TIMESTAMPTZ NOT NULL
 );
 CREATE INDEX IF NOT EXISTS orders_event_user_idx ON orders(event_id,user_id);
 CREATE TABLE IF NOT EXISTS order_seats (
 order_id BIGINT NOT NULL REFERENCES orders(id),
 seat_id BIGINT NOT NULL CHECK(seat_id>0),
 PRIMARY KEY(order_id,seat_id)
 );
 CREATE TABLE IF NOT EXISTS payments (
 id BIGSERIAL PRIMARY KEY,
 order_id BIGINT NOT NULL UNIQUE REFERENCES orders(id),
 amount BIGINT NOT NULL CHECK(amount>=0),
 paid_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp()
 );
 ALTER TABLE payments ADD COLUMN IF NOT EXISTS published BOOLEAN NOT NULL DEFAULT FALSE;`
	_, err := s.db.Exec(ctx, sql)
	return err
}
