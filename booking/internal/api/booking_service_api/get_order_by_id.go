package booking_service_api

import (
	"context"
	"github.com/DOBROV1K/ticketflow/booking/internal/pb/booking_api"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func (s *BookingServiceAPI) GetOrderByID(ctx context.Context, req *booking_api.OrderRequest) (*booking_api.OrderInfoModel, error) {
	o, err := s.bookingService.GetOrderByID(ctx, req.GetId(), req.GetUserId())
	if err != nil {
		return nil, apiError(err)
	}

	return &booking_api.OrderInfoModel{
		Id: o.ID, UserId: o.UserID, EventId: o.EventID, SeatIds: o.SeatIDs,
		Amount: o.Amount, Status: o.Status,
		ExpiresAt: timestamppb.New(o.ExpiresAt), CreatedAt: timestamppb.New(o.CreatedAt),
	}, nil
}
