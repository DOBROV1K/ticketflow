package bookingService

import (
	"context"
	"errors"

	"github.com/DOBROV1K/ticketflow/booking/internal/models"
)

type BookingStorage interface {
	CreateOrder(context.Context, *models.OrderInfo, int) (int64, error)
	GetOrderByID(context.Context, int64) (*models.OrderInfo, error)
	CancelOrder(context.Context, int64, int64) error
	PayOrder(context.Context, int64, int64) (*models.PaymentInfo, error)
	GetPaymentByOrderID(context.Context, int64) (*models.PaymentInfo, error)
	MarkPublished(context.Context, int64) error
}

type RedisStorage interface {
	LockSeats(context.Context, *models.OrderInfo) error
	UnlockSeats(context.Context, *models.OrderInfo) error
}

type CatalogClient interface {
	GetEvent(context.Context, int64) (*models.EventInfo, error)
}

type TicketProducer interface {
	PublishOrderPaid(context.Context, models.OrderPaid) error
}

var (
	ErrEventUnavailable   = errors.New("продажа билетов на мероприятие закрыта")
	ErrSeatNotFound       = errors.New("место отсутствует в зале")
	ErrNotOwner           = errors.New("заказ принадлежит другому пользователю")
	ErrPublicationPending = errors.New("оплата сохранена, отправка в Ticket не подтверждена")
)

type BookingService struct {
	bookingStorage BookingStorage
	redisStorage   RedisStorage
	catalogClient  CatalogClient
	ticketProducer TicketProducer
	limit          int
}

func NewBookingService(storage BookingStorage, redis RedisStorage, catalog CatalogClient, producer TicketProducer, limit int) *BookingService {
	return &BookingService{bookingStorage: storage, redisStorage: redis, catalogClient: catalog, ticketProducer: producer, limit: limit}
}
