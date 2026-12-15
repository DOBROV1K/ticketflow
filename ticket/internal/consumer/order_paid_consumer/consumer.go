package orderpaidconsumer

import (
	"context"

	"github.com/segmentio/kafka-go"
)

type orderPaidProcessor interface {
	Handle(context.Context, []byte) error
}

type messageReader interface {
	FetchMessage(context.Context) (kafka.Message, error)
	CommitMessages(context.Context, ...kafka.Message) error
	Close() error
}

type OrderPaidConsumer struct {
	processor orderPaidProcessor
	reader    messageReader
}

func NewOrderPaidConsumer(processor orderPaidProcessor, brokers []string, topic, group string) *OrderPaidConsumer {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers: brokers, Topic: topic, GroupID: group, StartOffset: kafka.FirstOffset,
	})
	return &OrderPaidConsumer{processor: processor, reader: reader}
}
