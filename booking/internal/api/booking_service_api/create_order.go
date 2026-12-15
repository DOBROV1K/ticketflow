package booking_service_api

import (
	"context"

	"github.com/DOBROV1K/ticketflow/booking/internal/pb/booking_api"
)

func (s *BookingServiceAPI) CreateOrder(ctx context.Context, req *booking_api.CreateOrderRequest) (*booking_api.CreateOrderResponse, error) {
	id, err := s.bookingService.CreateOrder(ctx, req.GetUserId(), req.GetEventId(), req.GetSeatIds())
	if err != nil {
		return nil, apiError(err)
	}

	return &booking_api.CreateOrderResponse{Id: id}, nil
}
