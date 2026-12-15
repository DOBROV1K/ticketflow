package bootstrap

import (
	"github.com/DOBROV1K/ticketflow/catalog/config"
	"github.com/DOBROV1K/ticketflow/catalog/internal/services/catalogService"
	"github.com/DOBROV1K/ticketflow/catalog/internal/storage/pgstorage"
)

func InitCatalogService(storage *pgstorage.PGstorage, cfg *config.Config) *catalogService.CatalogService {
	settings := cfg.CatalogServiceSettings
	return catalogService.NewCatalogService(storage, settings.MinNameLen, settings.MaxNameLen)
}
