package bootstrap

import (
	server "github.com/DOBROV1K/ticketflow/catalog/internal/api/catalog_service_api"
	"github.com/DOBROV1K/ticketflow/catalog/internal/services/catalogService"
)

func InitCatalogServiceAPI(service *catalogService.CatalogService) *server.CatalogServiceAPI {
	return server.NewCatalogServiceAPI(service)
}
