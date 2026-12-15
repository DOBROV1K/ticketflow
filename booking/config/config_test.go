package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestLoadBookingConfig(t *testing.T) {
	cfg, err := LoadConfig("../config.yaml")
	require.NoError(t, err)
	require.Equal(t, "orders_db", cfg.Database.DBName)
	require.Equal(t, 15433, cfg.Database.Port)
	require.Equal(t, 16379, cfg.Redis.Port)
	require.Equal(t, 19092, cfg.Kafka.Port)
	require.Equal(t, "ticket_events", cfg.Kafka.TicketEventTopicName)
	require.Equal(t, "127.0.0.1:50051", cfg.Clients.CatalogAddr)
	require.Equal(t, 8082, cfg.Server.HTTPPort)
	require.Equal(t, 50052, cfg.Server.GRPCPort)
	require.Equal(t, 15*time.Minute, cfg.BookingServiceSettings.LockTTL)
	require.Positive(t, cfg.BookingServiceSettings.MaxTicketsPerUserPerEvent)
}

func TestLoadConfigErrors(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	_, err := LoadConfig(path)
	require.ErrorIs(t, err, os.ErrNotExist)
	require.NoError(t, os.WriteFile(path, []byte("BookingServiceSettings:\n  lockTTL: invalid"), 0600))
	_, err = LoadConfig(path)
	require.ErrorContains(t, err, "failed to unmarshal YAML")
}
