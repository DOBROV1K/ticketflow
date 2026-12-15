package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"golang.org/x/sync/errgroup"

	"github.com/DOBROV1K/ticketflow/ticket/config"
	"github.com/DOBROV1K/ticketflow/ticket/internal/bootstrap"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	cfg, err := config.LoadConfig(os.Getenv("configPath"))
	if err != nil {
		panic(err)
	}

	storage := bootstrap.InitPGStorage(cfg)
	defer storage.Close()

	service := bootstrap.InitTicketService(storage)

	consumer := bootstrap.InitOrderPaidConsumer(service, cfg)
	slog.Info("Ticket: запуск чтения Kafka", "topic", cfg.Kafka.TicketEventTopicName)

	api := bootstrap.InitTicketServiceAPI(service)

	group, ctx := errgroup.WithContext(ctx)
	group.Go(func() error { return consumer.Consume(ctx) })
	group.Go(func() error { return bootstrap.AppRun(ctx, api, cfg.Server) })

	if err := group.Wait(); err != nil {
		panic(err)
	}
}
