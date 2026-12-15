package ticket_service_api

import (
	"context"
	"errors"

	"github.com/DOBROV1K/ticketflow/ticket/internal/models"
	"github.com/DOBROV1K/ticketflow/ticket/internal/pb/ticket_api"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ticketService interface {
	GetTicketsByOrderID(context.Context, int64, int64) ([]*models.TicketInfo, error)
	GetTicketQR(context.Context, int64, int64) ([]byte, error)
	UseTicket(context.Context, int64, string) error
}

type TicketServiceAPI struct {
	ticket_api.UnimplementedTicketServiceServer
	ticketService ticketService
}

func NewTicketServiceAPI(service ticketService) *TicketServiceAPI {
	return &TicketServiceAPI{ticketService: service}
}

func apiError(err error) error {
	switch {
	case errors.Is(err, models.ErrTicketInactive):
		return status.Error(codes.NotFound, models.ErrTicketInactive.Error())
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return status.FromContextError(err).Err()
	default:
		return status.Error(codes.Internal, "ошибка обработки билета")
	}
}
