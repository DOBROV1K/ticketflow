package catalogService

import (
	"context"

	"github.com/DOBROV1K/ticketflow/catalog/internal/models"
)

func (s *CatalogService) CreateSeats(ctx context.Context, seats []*models.SeatInfo) error {
	if err := validateSeats(seats); err != nil {
		return err
	}

	return s.catalogStorage.CreateSeats(ctx, seats)
}

func (s *CatalogService) GetSeatsByHallID(ctx context.Context, hallID int64) ([]*models.SeatInfo, error) {
	return s.catalogStorage.GetSeatsByHallID(ctx, hallID)
}

// GetSeatsByEventID возвращает схему зала. Занятость мест определяет Booking.
func (s *CatalogService) GetSeatsByEventID(ctx context.Context, eventID int64) ([]*models.SeatInfo, error) {
	event, err := s.GetEventByID(ctx, eventID)
	if err != nil {
		return nil, err
	}

	return s.GetSeatsByHallID(ctx, event.HallID)
}
