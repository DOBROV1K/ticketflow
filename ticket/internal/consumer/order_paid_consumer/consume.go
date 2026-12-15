package orderpaidconsumer

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/DOBROV1K/ticketflow/ticket/internal/models"
)

func (c *OrderPaidConsumer) Consume(ctx context.Context) error {
	defer c.reader.Close()

	for {
		msg, err := c.reader.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}

			slog.Error("чтение Kafka", "error", err)
			if !waitRetry(ctx) {
				return nil
			}

			continue
		}

		// При ошибке БД не читаем следующий заказ до успешной записи текущего.
		for {
			err = c.processor.Handle(ctx, msg.Value)
			if err == nil {
				break
			}
			if errors.Is(err, models.ErrInvalidEvent) || errors.Is(err, models.ErrConflict) {
				slog.Error("пропущено некорректное событие", "partition", msg.Partition, "offset", msg.Offset, "error", err)
				break
			}

			if ctx.Err() != nil {
				return nil
			}

			slog.Error("повтор выпуска билетов", "offset", msg.Offset, "error", err)
			if !waitRetry(ctx) {
				return nil
			}
		}

		if err := c.reader.CommitMessages(ctx, msg); err != nil {
			if ctx.Err() != nil {
				return nil
			}

			return fmt.Errorf("подтверждение Kafka: %w", err)
		}
	}
}

func waitRetry(ctx context.Context) bool {
	select {
	case <-ctx.Done():
		return false
	case <-time.After(time.Second):
		return true
	}
}
