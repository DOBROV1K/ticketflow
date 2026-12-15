package bookingService

import (
	"context"
	"fmt"

	"github.com/DOBROV1K/ticketflow/booking/internal/models"
)

// Повторный запрос после сбоя Kafka использует уже сохранённый платёж.
func (s *BookingService) PayOrder(ctx context.Context, id, userID int64) (*models.PaymentInfo, error) {
	order, err := s.GetOrderByID(ctx, id, userID)
	if err != nil {
		return nil, err
	}

	var payment *models.PaymentInfo

	switch order.Status {
	case models.Reserved:
		payment, err = s.bookingStorage.PayOrder(ctx, id, userID)
	case models.Paid:
		payment, err = s.bookingStorage.GetPaymentByOrderID(ctx, id)
	default:
		return nil, models.ErrOrderInactive
	}
	if err != nil {
		return nil, err
	}

	if payment.Published {
		return payment, nil
	}

	s.unlock(ctx, order)

	event := models.OrderPaid{OrderID: id, UserID: order.UserID, EventID: order.EventID, SeatIDs: order.SeatIDs, PaymentID: payment.ID, Amount: payment.Amount, PaidAt: payment.PaidAt}

	if err := s.ticketProducer.PublishOrderPaid(ctx, event); err != nil {
		return payment, fmt.Errorf("%w: %w", ErrPublicationPending, err)
	}

	if err := s.bookingStorage.MarkPublished(ctx, id); err != nil {
		return payment, fmt.Errorf("%w: %w", ErrPublicationPending, err)
	}

	payment.Published = true
	return payment, nil
}
