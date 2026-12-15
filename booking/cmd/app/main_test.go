package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMissingConfig(t *testing.T) {
	t.Setenv("configPath", filepath.Join(t.TempDir(), "missing.yaml"))
	require.Panics(t, main)
}

func TestBookingConnections(t *testing.T) {
	if os.Getenv("BOOKING_INTEGRATION_TESTS") != "1" {
		t.Skip("set BOOKING_INTEGRATION_TESTS=1 to check PostgreSQL and Redis")
	}
	data, err := os.ReadFile("../../config.yaml")
	require.NoError(t, err)
	path := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, os.WriteFile(path, []byte(strings.NewReplacer("http_port: 8082", "http_port: 0", "grpc_port: 50052", "grpc_port: 0").Replace(string(data))), 0600))
	t.Setenv("configPath", path)
	t.Setenv("swaggerPath", "../../internal/pb/swagger/booking_api/booking.swagger.json")
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	require.NotPanics(t, func() { run(ctx) })
}
