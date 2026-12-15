package bootstrap

import (
	"net"
	"strconv"

	"github.com/DOBROV1K/ticketflow/ticket/config"
	consumer "github.com/DOBROV1K/ticketflow/ticket/internal/consumer/order_paid_consumer"
	processor "github.com/DOBROV1K/ticketflow/ticket/internal/services/processors/order_paid_processor"
	"github.com/DOBROV1K/ticketflow/ticket/internal/services/ticketService"
)

func InitOrderPaidConsumer(service *ticketService.TicketService, cfg *config.Config) *consumer.OrderPaidConsumer {
	k := cfg.Kafka
	addr := net.JoinHostPort(k.Host, strconv.Itoa(k.Port))
	return consumer.NewOrderPaidConsumer(processor.NewOrderPaidProcessor(service), []string{addr}, k.TicketEventTopicName, k.GroupID)
}
