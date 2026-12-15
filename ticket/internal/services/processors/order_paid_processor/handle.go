package orderpaidprocessor

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/DOBROV1K/ticketflow/ticket/internal/models"
)

type ticketService interface {
	IssueTickets(context.Context, *models.OrderPaid) error
}

type OrderPaidProcessor struct{ ticketService ticketService }

func NewOrderPaidProcessor(service ticketService) *OrderPaidProcessor {
	return &OrderPaidProcessor{ticketService: service}
}

func (p *OrderPaidProcessor) Handle(ctx context.Context, data []byte) error {
	var event models.OrderPaid
	if err := json.Unmarshal(data, &event); err != nil {
		return fmt.Errorf("%w: %v", models.ErrInvalidEvent, err)
	}

	return p.ticketService.IssueTickets(ctx, &event)
}
