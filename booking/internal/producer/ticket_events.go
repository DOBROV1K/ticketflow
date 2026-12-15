package producer

import (
	"context"
	"encoding/json"
	"strconv"
	"time"

	"github.com/DOBROV1K/ticketflow/booking/internal/models"
	"github.com/segmentio/kafka-go"
)

type TicketProducer struct{ writer *kafka.Writer }

func NewTicketProducer(addr, topic string) *TicketProducer {
	return &TicketProducer{writer: &kafka.Writer{
		Addr: kafka.TCP(addr), Topic: topic, Balancer: &kafka.Hash{},
		RequiredAcks: kafka.RequireAll, AllowAutoTopicCreation: true,
		BatchTimeout: 10 * time.Millisecond, MaxAttempts: 5,
	}}
}

func (p *TicketProducer) Close() error { return p.writer.Close() }

func (p *TicketProducer) PublishOrderPaid(ctx context.Context, event models.OrderPaid) error {
	data, err := json.Marshal(event)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	return p.writer.WriteMessages(ctx, kafka.Message{Key: []byte(strconv.FormatInt(event.OrderID, 10)), Value: data})
}
