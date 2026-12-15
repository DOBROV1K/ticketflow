package ticket_service_api

import (
	"context"
	"strings"

	"github.com/DOBROV1K/ticketflow/ticket/internal/models"
	"github.com/DOBROV1K/ticketflow/ticket/internal/pb/ticket_api"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *TicketServiceAPI) UseTicket(ctx context.Context, req *ticket_api.UseTicketRequest) (*ticket_api.UseTicketResponse, error) {
	token := strings.TrimSpace(req.GetToken())
	if req.GetEventId() <= 0 || token == "" {
		return nil, status.Error(codes.InvalidArgument, "укажите eventId и token")
	}

	if err := s.ticketService.UseTicket(ctx, req.GetEventId(), token); err != nil {
		return nil, apiError(err)
	}

	return &ticket_api.UseTicketResponse{Status: models.Used}, nil
}
