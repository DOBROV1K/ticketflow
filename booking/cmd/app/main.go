package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/DOBROV1K/ticketflow/booking/config"
	"github.com/DOBROV1K/ticketflow/booking/internal/bootstrap"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	run(ctx)
}

func run(ctx context.Context) {
	cfg, err := config.LoadConfig(os.Getenv("configPath"))
	if err != nil {
		panic(fmt.Errorf("ошибка чтения конфига Booking: %w", err))
	}

	storage := bootstrap.InitPGStorage(cfg)
	defer storage.Close()

	redisStorage := bootstrap.InitRedis(cfg)
	defer redisStorage.Close()

	catalogClient := bootstrap.InitCatalogClient(cfg)
	defer catalogClient.Close()

	ticketProducer := bootstrap.InitTicketProducer(cfg)
	defer ticketProducer.Close()

	service := bootstrap.InitBookingService(storage, redisStorage, catalogClient, ticketProducer, cfg)

	api := bootstrap.InitBookingServiceAPI(service)

	if err := bootstrap.AppRun(ctx, api, cfg.Server); err != nil {
		panic(err)
	}
}
