package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadCatalogConfig(t *testing.T) {
	cfg, err := LoadConfig("../config.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Database.DBName != "catalog_db" || cfg.Database.SSLMode != "disable" {
		t.Error("unexpected local database settings")
	}
	if cfg.Server.HTTPPort != 8080 || cfg.Server.GRPCPort != 50051 {
		t.Errorf("unexpected server ports: %+v", cfg.Server)
	}
	if cfg.Clients.BookingAddr != "localhost:50052" {
		t.Errorf("unexpected Booking address: %q", cfg.Clients.BookingAddr)
	}
	if cfg.CatalogServiceSettings != (CatalogServiceSettings{MinNameLen: 1, MaxNameLen: 50}) {
		t.Errorf("unexpected name limits: %+v", cfg.CatalogServiceSettings)
	}
}

func TestLoadMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.yaml")
	if _, err := LoadConfig(path); err == nil || !strings.Contains(err.Error(), "failed to read config file") {
		t.Fatalf("expected file read error, got %v", err)
	}
}

func TestLoadMalformedYAML(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("server: ["), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadConfig(path); err == nil || !strings.Contains(err.Error(), "failed to unmarshal YAML") {
		t.Fatalf("expected YAML error, got %v", err)
	}
}
