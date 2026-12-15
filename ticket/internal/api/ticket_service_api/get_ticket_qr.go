package ticket_service_api

import (
	"context"

	"github.com/DOBROV1K/ticketflow/ticket/internal/pb/ticket_api"
	"google.golang.org/genproto/googleapis/api/httpbody"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *TicketServiceAPI) GetTicketQR(ctx context.Context, req *ticket_api.GetTicketQRRequest) (*httpbody.HttpBody, error) {
	if req.GetId() <= 0 || req.GetUserId() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "укажите id билета и userId")
	}

	data, err := s.ticketService.GetTicketQR(ctx, req.GetId(), req.GetUserId())
	if err != nil {
		return nil, apiError(err)
	}

	return &httpbody.HttpBody{ContentType: "image/png", Data: data}, nil
}
