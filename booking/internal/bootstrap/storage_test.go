package bootstrap

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/DOBROV1K/ticketflow/booking/config"
	"github.com/DOBROV1K/ticketflow/booking/internal/models"
	"github.com/DOBROV1K/ticketflow/booking/internal/storage/pgstorage"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"
)

func bookingConfig(t *testing.T) *config.Config {
	t.Helper()
	if os.Getenv("BOOKING_INTEGRATION_TESTS") != "1" {
		t.Skip("requires Booking PostgreSQL and Redis")
	}
	cfg, err := config.LoadConfig("../../config.yaml")
	require.NoError(t, err)
	return cfg
}

func testBookingStorage(t *testing.T, cfg *config.Config) *pgstorage.PGstorage {
	t.Helper()
	ctx := t.Context()
	db := cfg.Database
	url := url.URL{Scheme: "postgres", Host: net.JoinHostPort(db.Host, strconv.Itoa(db.Port)), User: url.UserPassword(db.Username, db.Password), Path: db.DBName, RawQuery: "sslmode=" + db.SSLMode}
	conn, err := pgx.Connect(ctx, url.String())
	require.NoError(t, err)
	t.Cleanup(func() { conn.Close(context.Background()) })
	schema := fmt.Sprintf("booking_test_%d", time.Now().UnixNano())
	_, err = conn.Exec(ctx, "CREATE SCHEMA "+schema)
	require.NoError(t, err)
	t.Cleanup(func() {
		_, err := conn.Exec(context.Background(), "DROP SCHEMA "+schema+" CASCADE")
		require.NoError(t, err)
	})
	t.Setenv("PGOPTIONS", "-c search_path="+schema)
	pg := InitPGStorage(cfg)
	t.Cleanup(pg.Close)
	return pg
}

func TestBookingStorage(t *testing.T) {
	cfg := bookingConfig(t)
	ctx := t.Context()
	pg := testBookingStorage(t, cfg)
	r := InitRedis(cfg)
	defer r.Close()
	event := time.Now().UnixNano()
	o := &models.OrderInfo{UserID: 1, EventID: event, SeatIDs: []int64{2, 1}, Amount: 700}
	require.NoError(t, r.LockSeats(ctx, o))
	defer r.UnlockSeats(ctx, o)
	require.WithinDuration(t, time.Now().Add(15*time.Minute), o.ExpiresAt, 5*time.Second)
	id, err := pg.CreateOrder(ctx, o, 2)
	require.NoError(t, err)
	stored, err := pg.GetOrderByID(ctx, id)
	require.NoError(t, err)
	require.Equal(t, models.Reserved, stored.Status)
	require.Equal(t, []int64{1, 2}, stored.SeatIDs)
	require.Equal(t, o.LockToken, stored.LockToken)
	require.ErrorIs(t, pg.CancelOrder(ctx, id, 9), models.ErrOrderInactive)
	_, err = pg.PayOrder(ctx, id, 9)
	require.ErrorIs(t, err, models.ErrOrderInactive)
	payment, err := pg.PayOrder(ctx, id, 1)
	require.NoError(t, err)
	require.Equal(t, o.Amount, payment.Amount)
	p, err := pg.GetPaymentByOrderID(ctx, id)
	require.NoError(t, err)
	require.Equal(t, payment, p)
	_, err = pg.PayOrder(ctx, id, 1)
	require.ErrorIs(t, err, models.ErrOrderInactive)
	require.ErrorIs(t, pg.CancelOrder(ctx, id, 1), models.ErrOrderInactive)
	require.NoError(t, r.UnlockSeats(ctx, stored))

	next := &models.OrderInfo{UserID: 2, EventID: event, SeatIDs: []int64{1}, LockToken: "second", ExpiresAt: o.ExpiresAt}
	_, err = pg.CreateOrder(ctx, next, 2)
	require.ErrorIs(t, err, models.ErrSeatTaken)
	next.SeatIDs = []int64{3}
	next.UserID = 1
	_, err = pg.CreateOrder(ctx, next, 2)
	require.ErrorIs(t, err, models.ErrTicketLimit)
	next.UserID = 2
	id, err = pg.CreateOrder(ctx, next, 2)
	require.NoError(t, err)
	require.NoError(t, pg.CancelOrder(ctx, id, 2))
	_, err = pg.PayOrder(ctx, id, 2)
	require.ErrorIs(t, err, models.ErrOrderInactive)
	next.LockToken = "third"
	next.ExpiresAt = time.Now().Add(-time.Minute)
	_, err = pg.CreateOrder(ctx, next, 2)
	require.ErrorIs(t, err, models.ErrOrderInactive)
	next.ExpiresAt = o.ExpiresAt
	_, err = pg.CreateOrder(ctx, next, 2)
	require.NoError(t, err)
}

func TestRedisReservations(t *testing.T) {
	cfg := bookingConfig(t)
	cfg.BookingServiceSettings.MaxTicketsPerUserPerEvent = 2
	r := InitRedis(cfg)
	defer r.Close()
	ctx := t.Context()
	event := time.Now().UnixNano()
	order := func(user int64, seats ...int64) *models.OrderInfo {
		return &models.OrderInfo{EventID: event, UserID: user, SeatIDs: seats}
	}
	require.ErrorIs(t, r.LockSeats(ctx, order(1, 1, 1)), models.ErrInvalidOrder)
	a, b := order(1, 1), order(2, 1)
	start := make(chan struct{})
	results := make(chan error, 2)
	for _, o := range []*models.OrderInfo{a, b} {
		go func() { <-start; results <- r.LockSeats(ctx, o) }()
	}
	close(start)
	first, second := <-results, <-results
	if first != nil {
		first, second = second, first
	}
	require.NoError(t, first)
	require.ErrorIs(t, second, models.ErrSeatTaken)
	if a.LockToken == "" {
		a, b = b, a
	}
	defer r.UnlockSeats(ctx, a)
	require.ErrorIs(t, r.LockSeats(ctx, order(a.UserID, 2, 3)), models.ErrTicketLimit)
	require.ErrorIs(t, r.LockSeats(ctx, order(b.UserID, 2, 1)), models.ErrSeatTaken)
	free := order(b.UserID, 2)
	require.NoError(t, r.LockSeats(ctx, free))
	defer r.UnlockSeats(ctx, free)
	require.NoError(t, r.UnlockSeats(ctx, a))
	require.NoError(t, r.LockSeats(ctx, b))
	defer r.UnlockSeats(ctx, b)
	require.NoError(t, r.UnlockSeats(ctx, a))
	require.ErrorIs(t, r.LockSeats(ctx, order(3, 1)), models.ErrSeatTaken)
}

func TestRedisExpiry(t *testing.T) {
	cfg := bookingConfig(t)
	cfg.BookingServiceSettings.LockTTL = 100 * time.Millisecond
	cfg.BookingServiceSettings.MaxTicketsPerUserPerEvent = 1
	r := InitRedis(cfg)
	defer r.Close()
	ctx := t.Context()
	o := models.OrderInfo{UserID: 1, EventID: time.Now().UnixNano(), SeatIDs: []int64{1}}
	next := o
	require.NoError(t, r.LockSeats(ctx, &o))
	require.Eventually(t, func() bool { return r.LockSeats(ctx, &next) == nil }, 2*time.Second, 20*time.Millisecond)
	require.NotEqual(t, o.LockToken, next.LockToken)
	require.NoError(t, r.UnlockSeats(ctx, &next))
}

// Два заказа одного покупателя на разные места конкурируют за один лимит.
func TestRedisConcurrentLimit(t *testing.T) {
	cfg := bookingConfig(t)
	cfg.BookingServiceSettings.MaxTicketsPerUserPerEvent = 2
	r := InitRedis(cfg)
	defer r.Close()
	ctx := t.Context()
	event := time.Now().UnixNano()
	a := &models.OrderInfo{EventID: event, UserID: 1, SeatIDs: []int64{1, 2}}
	b := &models.OrderInfo{EventID: event, UserID: 1, SeatIDs: []int64{3, 4}}
	start := make(chan struct{})
	results := make(chan error, 2)
	for _, order := range []*models.OrderInfo{a, b} {
		go func() { <-start; results <- r.LockSeats(ctx, order) }()
	}
	close(start)
	first, second := <-results, <-results
	if first != nil {
		first, second = second, first
	}
	require.NoError(t, first)
	require.ErrorIs(t, second, models.ErrTicketLimit)
	if a.LockToken == "" {
		a, b = b, a
	}
	require.Empty(t, b.LockToken)
	require.NoError(t, r.UnlockSeats(ctx, a))
	require.NoError(t, r.LockSeats(ctx, b))
	require.NoError(t, r.UnlockSeats(ctx, b))
}
