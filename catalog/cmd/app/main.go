package main

import (
	"fmt"
	"os"

	"github.com/DOBROV1K/ticketflow/catalog/config"
	"github.com/DOBROV1K/ticketflow/catalog/internal/bootstrap"
)

func main() {
	cfg, err := config.LoadConfig(os.Getenv("configPath"))
	if err != nil {
		panic(fmt.Sprintf("ошибка парсинга конфига, %v", err))
	}

	storage := bootstrap.InitPGStorage(cfg)
	defer storage.Close()

	catalogService := bootstrap.InitCatalogService(storage, cfg)

	catalogAPI := bootstrap.InitCatalogServiceAPI(catalogService)

	bootstrap.AppRun(*catalogAPI, cfg.Server)
}
