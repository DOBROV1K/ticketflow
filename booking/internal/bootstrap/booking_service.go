package bootstrap

import (
	"net"
	"strconv"

	"github.com/DOBROV1K/ticketflow/booking/config"
	"github.com/DOBROV1K/ticketflow/booking/internal/clients/catalog"
	"github.com/DOBROV1K/ticketflow/booking/internal/producer"
	"github.com/DOBROV1K/ticketflow/booking/internal/services/bookingService"
	"github.com/DOBROV1K/ticketflow/booking/internal/storage/pgstorage"
	"github.com/DOBROV1K/ticketflow/booking/internal/storage/redisstorage"
)

func InitCatalogClient(cfg *config.Config) *catalog.Client {
	client, err := catalog.NewClient(cfg.Clients.CatalogAddr)
	if err != nil {
		panic(err)
	}

	return client
}

func InitTicketProducer(cfg *config.Config) *producer.TicketProducer {
	addr := net.JoinHostPort(cfg.Kafka.Host, strconv.Itoa(cfg.Kafka.Port))
	return producer.NewTicketProducer(addr, cfg.Kafka.TicketEventTopicName)
}

func InitBookingService(storage *pgstorage.PGstorage, redis *redisstorage.RedisStorage, client *catalog.Client, producer *producer.TicketProducer, cfg *config.Config) *bookingService.BookingService {
	return bookingService.NewBookingService(storage, redis, client, producer, cfg.BookingServiceSettings.MaxTicketsPerUserPerEvent)
}
