package booking_service_api

import (
	"context"
	"errors"

	"github.com/DOBROV1K/ticketflow/booking/internal/models"
	"github.com/DOBROV1K/ticketflow/booking/internal/pb/booking_api"
	"github.com/DOBROV1K/ticketflow/booking/internal/services/bookingService"
	"github.com/jackc/pgx/v5"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type bookingServiceAPI interface {
	CreateOrder(context.Context, int64, int64, []int64) (int64, error)
	GetOrderByID(context.Context, int64, int64) (*models.OrderInfo, error)
	CancelOrder(context.Context, int64, int64) error
	PayOrder(context.Context, int64, int64) (*models.PaymentInfo, error)
}

type BookingServiceAPI struct {
	booking_api.UnimplementedBookingServiceServer
	bookingService bookingServiceAPI
}

func NewBookingServiceAPI(service bookingServiceAPI) *BookingServiceAPI {
	return &BookingServiceAPI{bookingService: service}
}

func apiError(err error) error {
	switch {
	case errors.Is(err, models.ErrInvalidOrder):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, models.ErrSeatTaken):
		return status.Error(codes.AlreadyExists, err.Error())
	case errors.Is(err, models.ErrTicketLimit):
		return status.Error(codes.ResourceExhausted, err.Error())
	case errors.Is(err, models.ErrOrderInactive), errors.Is(err, bookingService.ErrEventUnavailable):
		return status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, bookingService.ErrNotOwner):
		return status.Error(codes.PermissionDenied, err.Error())
	case errors.Is(err, pgx.ErrNoRows), errors.Is(err, bookingService.ErrSeatNotFound), status.Code(err) == codes.NotFound:
		return status.Error(codes.NotFound, "заказ, мероприятие или место не найдены")
	case errors.Is(err, context.DeadlineExceeded), status.Code(err) == codes.DeadlineExceeded:
		return status.Error(codes.DeadlineExceeded, "истекло время ожидания")
	case errors.Is(err, context.Canceled):
		return status.Error(codes.Canceled, "запрос отменён")
	case status.Code(err) == codes.Unavailable:
		return status.Error(codes.Unavailable, "Catalog недоступен")
	default:
		return status.Error(codes.Internal, "ошибка обработки заказа")
	}
}
