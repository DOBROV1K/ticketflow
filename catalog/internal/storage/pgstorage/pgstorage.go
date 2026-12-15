package pgstorage

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pkg/errors"
)

type PGstorage struct {
	db *pgxpool.Pool
}

func NewPGStorage(connString string) (*PGstorage, error) {
	config, err := pgxpool.ParseConfig(connString)
	if err != nil {
		return nil, errors.Wrap(err, "ошибка парсинга конфига")
	}

	db, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		return nil, errors.Wrap(err, "ошибка подключения")
	}

	storage := &PGstorage{
		db: db,
	}

	err = storage.initTables()
	if err != nil {
		db.Close()
		return nil, err
	}

	return storage, nil
}

func (s *PGstorage) Close() {
	s.db.Close()
}

func (s *PGstorage) initTables() error {
	const sql = `
    CREATE TABLE IF NOT EXISTS halls (
        id BIGSERIAL PRIMARY KEY,
        name TEXT NOT NULL,
        address TEXT NOT NULL
    );

    CREATE TABLE IF NOT EXISTS seats (
        id BIGSERIAL PRIMARY KEY,
        hall_id BIGINT NOT NULL REFERENCES halls(id),
        row_number BIGINT NOT NULL CHECK (row_number > 0),
        seat_number BIGINT NOT NULL CHECK (seat_number > 0),
        UNIQUE (hall_id, row_number, seat_number)
    );

    CREATE TABLE IF NOT EXISTS events (
        id BIGSERIAL PRIMARY KEY,
        name TEXT NOT NULL,
        description TEXT NOT NULL,
        hall_id BIGINT NOT NULL REFERENCES halls(id),
        start_time TIMESTAMPTZ NOT NULL,
        price BIGINT NOT NULL CHECK (price >= 0),
        status TEXT NOT NULL
    );
    `
	_, err := s.db.Exec(context.Background(), sql)
	if err != nil {
		return errors.Wrap(err, "create catalog tables")
	}

	return nil
}
