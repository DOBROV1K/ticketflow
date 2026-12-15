package bootstrap

import (
	"net"
	"testing"

	"github.com/DOBROV1K/ticketflow/catalog/config"
	"github.com/DOBROV1K/ticketflow/catalog/internal/models"
	"github.com/stretchr/testify/require"
)

func TestCatalogNameLimitsFromConfig(t *testing.T) {
	cfg := &config.Config{}
	cfg.CatalogServiceSettings.MinNameLen = 2
	cfg.CatalogServiceSettings.MaxNameLen = 4
	service := InitCatalogService(nil, cfg)
	for _, name := range []string{"А", "Арена"} {
		_, err := service.CreateHall(t.Context(), &models.HallInfo{Name: name, Address: "Мира, 10"})
		require.ErrorContains(t, err, "от 2 до 4")
	}
}

func TestInvalidDatabaseSettings(t *testing.T) {
	cfg := &config.Config{}
	cfg.Database.SSLMode = "invalid"
	require.Panics(t, func() { InitPGStorage(cfg) })
}

func TestServerPortInUse(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer listener.Close()
	addr := listener.Addr().String()
	api := InitCatalogServiceAPI(InitCatalogService(nil, &config.Config{}))
	var op *net.OpError
	require.ErrorAs(t, runGRPCServer(*api, addr), &op)
	require.Equal(t, "listen", op.Op)
	t.Setenv("swaggerPath", "../pb/swagger/catalog_api/catalog.swagger.json")
	require.ErrorAs(t, runGatewayServer(addr, addr), &op)
	require.Equal(t, "listen", op.Op)
}

func TestMissingSwagger(t *testing.T) {
	t.Setenv("swaggerPath", t.TempDir()+"/missing.json")
	require.Panics(t, func() { runGatewayServer("invalid", "invalid") })
}
