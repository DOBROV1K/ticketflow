package ticketService

import (
	"context"
	"testing"
	"time"

	"github.com/DOBROV1K/ticketflow/ticket/internal/models"
	"github.com/stretchr/testify/require"
)

func TestInvalidTickets(t *testing.T) {
	s := NewTicketService(nil)
	ctx := t.Context()
	require.ErrorIs(t, s.IssueTickets(ctx, nil), models.ErrInvalidEvent)
	order := &models.OrderPaid{OrderID: 1, EventID: 2, UserID: 3, PaymentID: 4, PaidAt: time.Now()}
	for _, ids := range [][]int64{nil, {0}, {1, 1}} {
		order.SeatIDs = ids
		require.ErrorIs(t, s.IssueTickets(ctx, order), models.ErrInvalidEvent)
	}
	_, err := s.GetTicketsByOrderID(ctx, 0, 1)
	require.ErrorIs(t, err, models.ErrTicketInactive)
	require.ErrorIs(t, s.UseTicket(ctx, 1, ""), models.ErrTicketInactive)
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	order.SeatIDs = []int64{1}
	require.ErrorIs(t, s.IssueTickets(cancelled, order), context.Canceled)
}
