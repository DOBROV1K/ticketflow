package booking_service_api

import (
	"context"
	"errors"
	"testing"

	"github.com/DOBROV1K/ticketflow/booking/internal/models"
	"github.com/DOBROV1K/ticketflow/booking/internal/pb/booking_api"
	"github.com/DOBROV1K/ticketflow/booking/internal/services/bookingService"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestAPIError(t *testing.T) {
	for _, tc := range []struct {
		err  error
		code codes.Code
	}{
		{models.ErrInvalidOrder, codes.InvalidArgument},
		{models.ErrSeatTaken, codes.AlreadyExists},
		{models.ErrTicketLimit, codes.ResourceExhausted},
		{models.ErrOrderInactive, codes.FailedPrecondition},
		{bookingService.ErrNotOwner, codes.PermissionDenied},
		{pgx.ErrNoRows, codes.NotFound},
		{context.DeadlineExceeded, codes.DeadlineExceeded},
		{context.Canceled, codes.Canceled},
		{status.Error(codes.Unavailable, "address"), codes.Unavailable},
		{errors.New("database details"), codes.Internal},
	} {
		require.Equal(t, tc.code, status.Code(apiError(tc.err)))
	}
}

type pendingOrder struct{ bookingServiceAPI }

func (pendingOrder) PayOrder(context.Context, int64, int64) (*models.PaymentInfo, error) {
	return &models.PaymentInfo{ID: 5, OrderID: 1, Amount: 300}, bookingService.ErrPublicationPending
}

func TestPaymentAwaitingKafka(t *testing.T) {
	api := NewBookingServiceAPI(pendingOrder{})
	p, err := api.PayOrder(t.Context(), &booking_api.OrderRequest{Id: 1, UserId: 2})
	require.NoError(t, err)
	require.Equal(t, int64(5), p.GetId())
	require.False(t, p.GetPublished())
}
