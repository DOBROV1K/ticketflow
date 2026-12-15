package booking_service_api

import (
	"context"
	"errors"
	"log/slog"

	"github.com/DOBROV1K/ticketflow/booking/internal/pb/booking_api"
	"github.com/DOBROV1K/ticketflow/booking/internal/services/bookingService"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func (s *BookingServiceAPI) PayOrder(ctx context.Context, req *booking_api.OrderRequest) (*booking_api.PaymentInfoModel, error) {
	p, err := s.bookingService.PayOrder(ctx, req.GetId(), req.GetUserId())
	if err != nil {
		if !errors.Is(err, bookingService.ErrPublicationPending) || p == nil {
			return nil, apiError(err)
		}

		slog.Warn("оплата сохранена, публикация не подтверждена", "order_id", req.GetId(), "error", err)
	}

	return &booking_api.PaymentInfoModel{
		Id: p.ID, OrderId: p.OrderID, Amount: p.Amount, PaidAt: timestamppb.New(p.PaidAt), Published: p.Published,
	}, nil
}
