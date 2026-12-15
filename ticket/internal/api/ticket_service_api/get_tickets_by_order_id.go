package ticket_service_api

import (
	"context"

	"github.com/DOBROV1K/ticketflow/ticket/internal/pb/ticket_api"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func (s *TicketServiceAPI) GetTicketsByOrderID(ctx context.Context, req *ticket_api.GetTicketsByOrderIDRequest) (*ticket_api.GetTicketsByOrderIDResponse, error) {
	if req.GetOrderId() <= 0 || req.GetUserId() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "укажите orderId и userId")
	}

	tickets, err := s.ticketService.GetTicketsByOrderID(ctx, req.GetOrderId(), req.GetUserId())
	if err != nil {
		return nil, apiError(err)
	}

	response := &ticket_api.GetTicketsByOrderIDResponse{}

	for _, t := range tickets {
		response.Tickets = append(response.Tickets, &ticket_api.TicketInfoModel{
			Id: t.ID, OrderId: t.OrderID, EventId: t.EventID, SeatId: t.SeatID,
			Status: t.Status, IssuedAt: timestamppb.New(t.IssuedAt),
		})
	}

	return response, nil
}
