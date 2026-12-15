package bookingService

import (
	"context"
	"log/slog"
	"math"
	"time"

	"github.com/DOBROV1K/ticketflow/booking/internal/models"
)

func (s *BookingService) CreateOrder(ctx context.Context, userID, eventID int64, seatIDs []int64) (int64, error) {
	order := &models.OrderInfo{UserID: userID, EventID: eventID, SeatIDs: seatIDs}
	if err := order.CheckSeats(); err != nil {
		return 0, err
	}

	if len(seatIDs) > s.limit {
		return 0, models.ErrTicketLimit
	}

	event, err := s.catalogClient.GetEvent(ctx, eventID)
	if err != nil {
		return 0, err
	}

	if event.Status != "PUBLISHED" || !event.StartTime.After(time.Now()) {
		return 0, ErrEventUnavailable
	}

	for _, id := range seatIDs {
		if !event.SeatIDs[id] {
			return 0, ErrSeatNotFound
		}
	}

	count := int64(len(seatIDs))

	if event.Price < 0 || event.Price > math.MaxInt64/count {
		return 0, models.ErrInvalidOrder
	}

	order.Amount = event.Price * count

	if err := s.redisStorage.LockSeats(ctx, order); err != nil {
		return 0, err
	}

	id, err := s.bookingStorage.CreateOrder(ctx, order, s.limit)
	if err != nil {
		s.unlock(ctx, order)
		return 0, err
	}

	return id, nil
}

func (s *BookingService) GetOrderByID(ctx context.Context, id, userID int64) (*models.OrderInfo, error) {
	if id <= 0 || userID <= 0 {
		return nil, models.ErrInvalidOrder
	}

	order, err := s.bookingStorage.GetOrderByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if order.UserID != userID {
		return nil, ErrNotOwner
	}

	return order, nil
}

func (s *BookingService) CancelOrder(ctx context.Context, id, userID int64) error {
	order, err := s.GetOrderByID(ctx, id, userID)
	if err != nil {
		return err
	}

	if err := s.bookingStorage.CancelOrder(ctx, id, userID); err != nil {
		return err
	}

	s.unlock(ctx, order)

	return nil
}

// Даже если клиент отключился, даём Redis время снять блокировку.
func (s *BookingService) unlock(ctx context.Context, order *models.OrderInfo) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
	defer cancel()

	if err := s.redisStorage.UnlockSeats(ctx, order); err != nil {
		slog.Warn("не удалось снять бронь до истечения TTL", "event_id", order.EventID, "error", err)
	}
}
