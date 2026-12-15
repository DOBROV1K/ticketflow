package booking_service_api

import (
	"context"

	"github.com/DOBROV1K/ticketflow/booking/internal/pb/booking_api"
)

func (s *BookingServiceAPI) CancelOrder(ctx context.Context, req *booking_api.OrderRequest) (*booking_api.CancelOrderResponse, error) {
	err := s.bookingService.CancelOrder(ctx, req.GetId(), req.GetUserId())
	if err != nil {
		return nil, apiError(err)
	}

	return &booking_api.CancelOrderResponse{}, nil
}
