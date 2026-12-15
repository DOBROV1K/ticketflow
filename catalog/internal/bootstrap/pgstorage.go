package bootstrap

import (
	"fmt"
	"net"
	"net/url"
	"strconv"

	"github.com/DOBROV1K/ticketflow/catalog/config"
	"github.com/DOBROV1K/ticketflow/catalog/internal/storage/pgstorage"
)

func InitPGStorage(cfg *config.Config) *pgstorage.PGstorage {
	db := cfg.Database
	dsn := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(db.Username, db.Password),
		Host:   net.JoinHostPort(db.Host, strconv.Itoa(db.Port)),
		Path:   db.DBName,
	}

	if db.SSLMode != "" {
		dsn.RawQuery = url.Values{"sslmode": {db.SSLMode}}.Encode()
	}

	storage, err := pgstorage.NewPGStorage(dsn.String())
	if err != nil {
		panic(fmt.Errorf("ошибка инициализации БД: %w", err))
	}

	return storage
}
