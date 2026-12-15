package ticketService

import (
	"context"
	"crypto/rand"
	"fmt"

	"github.com/DOBROV1K/ticketflow/ticket/internal/models"
	"github.com/skip2/go-qrcode"
)

type TicketStorage interface {
	GetTicketQR(context.Context, int64, int64) ([]byte, error)
	CreateTickets(context.Context, *models.OrderPaid, []*models.TicketInfo) error
	GetTicketsByOrderID(context.Context, int64, int64) ([]*models.TicketInfo, error)
	UseTicket(context.Context, int64, string) error
}

type TicketService struct{ ticketStorage TicketStorage }

func NewTicketService(storage TicketStorage) *TicketService {
	return &TicketService{ticketStorage: storage}
}

func (s *TicketService) IssueTickets(ctx context.Context, order *models.OrderPaid) error {
	if order == nil || order.OrderID <= 0 || order.PaymentID <= 0 || order.EventID <= 0 || order.UserID <= 0 || order.PaidAt.IsZero() || order.Amount < 0 || len(order.SeatIDs) == 0 {
		return models.ErrInvalidEvent
	}

	seen := make(map[int64]bool)

	for _, id := range order.SeatIDs {
		if id <= 0 || seen[id] {
			return models.ErrInvalidEvent
		}

		seen[id] = true
	}

	tickets := make([]*models.TicketInfo, 0, len(order.SeatIDs))

	for _, seatID := range order.SeatIDs {
		if err := ctx.Err(); err != nil {
			return err
		}

		// QR содержит только случайный код, без персональных данных покупателя.
		token := rand.Text()
		png, err := qrcode.Encode(token, qrcode.Medium, 256)
		if err != nil {
			return fmt.Errorf("генерация QR: %w", err)
		}

		tickets = append(tickets, &models.TicketInfo{
			OrderID: order.OrderID, UserID: order.UserID, EventID: order.EventID,
			SeatID: seatID, Token: token, QRCode: png, Status: models.Issued,
		})
	}

	return s.ticketStorage.CreateTickets(ctx, order, tickets)
}

func (s *TicketService) GetTicketsByOrderID(ctx context.Context, orderID, userID int64) ([]*models.TicketInfo, error) {
	if orderID <= 0 || userID <= 0 {
		return nil, models.ErrTicketInactive
	}

	return s.ticketStorage.GetTicketsByOrderID(ctx, orderID, userID)
}

func (s *TicketService) UseTicket(ctx context.Context, eventID int64, token string) error {
	if eventID <= 0 || token == "" {
		return models.ErrTicketInactive
	}

	return s.ticketStorage.UseTicket(ctx, eventID, token)
}

func (s *TicketService) GetTicketQR(ctx context.Context, id, userID int64) ([]byte, error) {
	if id <= 0 || userID <= 0 {
		return nil, models.ErrTicketInactive
	}

	return s.ticketStorage.GetTicketQR(ctx, id, userID)
}
