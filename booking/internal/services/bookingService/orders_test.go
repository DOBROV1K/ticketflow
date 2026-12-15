package bookingService

import (
	"context"
	"math"
	"testing"
	"time"

	"github.com/DOBROV1K/ticketflow/booking/internal/models"
	"github.com/stretchr/testify/require"
)

type catalogStub struct{ event *models.EventInfo }

func (c catalogStub) GetEvent(context.Context, int64) (*models.EventInfo, error) { return c.event, nil }

func TestCreateOrderValidation(t *testing.T) {
	future := time.Now().Add(time.Hour)
	event := &models.EventInfo{ID: 1, Status: "PUBLISHED", Price: 100, StartTime: future, SeatIDs: map[int64]bool{1: true, 2: true}}
	service := NewBookingService(nil, nil, catalogStub{event}, nil, 2)
	check := func(seats []int64, want error) {
		t.Helper()
		_, err := service.CreateOrder(t.Context(), 1, 1, seats)
		require.ErrorIs(t, err, want)
	}
	check([]int64{1, 1}, models.ErrInvalidOrder)
	check([]int64{1, 2, 3}, models.ErrTicketLimit)
	check([]int64{3}, ErrSeatNotFound)
	event.Status = "DRAFT"
	check([]int64{1}, ErrEventUnavailable)
	event.Status = "PUBLISHED"
	event.StartTime = time.Now().Add(-time.Hour)
	check([]int64{1}, ErrEventUnavailable)
	event.StartTime = future
	event.Price = math.MaxInt64
	check([]int64{1, 2}, models.ErrInvalidOrder)
}
