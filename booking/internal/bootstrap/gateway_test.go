package bootstrap

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	server "github.com/DOBROV1K/ticketflow/booking/internal/api/booking_service_api"
	"github.com/DOBROV1K/ticketflow/booking/internal/models"
	pb "github.com/DOBROV1K/ticketflow/booking/internal/pb/booking_api"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/encoding/protojson"
)

type testOrders struct{}

func (testOrders) CreateOrder(_ context.Context, user, event int64, seats []int64) (int64, error) {
	if user != 3 || event != 5 || len(seats) != 1 {
		return 0, models.ErrInvalidOrder
	}
	if seats[0] != 7 {
		return 0, models.ErrSeatTaken
	}
	return 9, nil
}
func (testOrders) GetOrderByID(_ context.Context, id, user int64) (*models.OrderInfo, error) {
	if id != 9 || user != 3 {
		return nil, models.ErrInvalidOrder
	}
	return &models.OrderInfo{ID: id, UserID: user, EventID: 5, SeatIDs: []int64{7}, Amount: 100, Status: models.Reserved, LockToken: "secret", CreatedAt: time.Unix(1, 0), ExpiresAt: time.Unix(901, 0)}, nil
}
func (testOrders) PayOrder(_ context.Context, id, user int64) (*models.PaymentInfo, error) {
	if id != 9 || user != 3 {
		return nil, models.ErrOrderInactive
	}
	return &models.PaymentInfo{ID: 11, OrderID: id, Published: true, Amount: 100, PaidAt: time.Unix(5, 0)}, nil
}
func (testOrders) CancelOrder(_ context.Context, id, user int64) error {
	if id != 9 || user != 3 {
		return models.ErrOrderInactive
	}
	return nil
}

func TestBookingGateway(t *testing.T) {
	for _, mode := range []string{"direct", "grpc"} {
		t.Run(mode, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
			defer cancel()
			api := server.NewBookingServiceAPI(testOrders{})
			var base string
			if mode == "direct" {
				mux := runtime.NewServeMux()
				require.NoError(t, pb.RegisterBookingServiceHandlerServer(ctx, mux, api))
				ts := httptest.NewServer(mux)
				defer ts.Close()
				base = ts.URL
			} else {
				t.Setenv("swaggerPath", "../pb/swagger/booking_api/booking.swagger.json")
				gl, err := net.Listen("tcp", "127.0.0.1:0")
				require.NoError(t, err)
				defer gl.Close()
				hl, err := net.Listen("tcp", "127.0.0.1:0")
				require.NoError(t, err)
				defer hl.Close()
				done := make(chan error, 1)
				go func() { done <- serve(ctx, api, gl, hl) }()
				defer func() { cancel(); require.NoError(t, <-done) }()
				base = "http://" + hl.Addr().String()
				conn, err := grpc.NewClient(gl.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
				require.NoError(t, err)
				defer conn.Close()
				client := pb.NewBookingServiceClient(conn)
				created, err := client.CreateOrder(ctx, &pb.CreateOrderRequest{UserId: 3, EventId: 5, SeatIds: []int64{7}}, grpc.WaitForReady(true))
				require.NoError(t, err)
				require.Equal(t, int64(9), created.GetId())
			}
			call := func(method, path, body string, want int) []byte {
				t.Helper()
				req, err := http.NewRequestWithContext(ctx, method, base+path, strings.NewReader(body))
				require.NoError(t, err)
				req.Header.Set("Content-Type", "application/json")
				res, err := http.DefaultClient.Do(req)
				require.NoError(t, err)
				defer res.Body.Close()
				data, err := io.ReadAll(res.Body)
				require.NoError(t, err)
				require.Equal(t, want, res.StatusCode, "%s %s: %s", method, path, data)
				return data
			}
			if mode == "grpc" {
				require.Contains(t, string(call("GET", "/docs/index.html", "", 200)), "Swagger UI")
				require.Contains(t, string(call("GET", "/swagger.json", "", 200)), "/orders/{id}/pay")
			}
			require.JSONEq(t, `{"id":"9"}`, string(call("POST", "/orders", `{"userId":3,"eventId":5,"seatIds":[7]}`, 200)))
			data := call("GET", "/orders/9?userId=3", "", 200)
			require.NotContains(t, string(data), "secret")
			var o pb.OrderInfoModel
			require.NoError(t, protojson.Unmarshal(data, &o))
			require.Equal(t, int64(9), o.GetId())
			require.Equal(t, int64(3), o.GetUserId())
			require.Equal(t, int64(5), o.GetEventId())
			require.Equal(t, []int64{7}, o.GetSeatIds())
			require.Equal(t, int64(100), o.GetAmount())
			require.Equal(t, models.Reserved, o.GetStatus())
			require.Equal(t, 15*time.Minute, o.GetExpiresAt().AsTime().Sub(o.GetCreatedAt().AsTime()))
			var p pb.PaymentInfoModel
			require.NoError(t, protojson.Unmarshal(call("POST", "/orders/9/pay", `{"userId":3}`, 200), &p))
			require.Equal(t, int64(11), p.GetId())
			require.Equal(t, o.Id, p.GetOrderId())
			require.Equal(t, o.Amount, p.GetAmount())
			require.Equal(t, int64(5), p.GetPaidAt().AsTime().Unix())
			require.True(t, p.GetPublished())
			require.JSONEq(t, "{}", string(call("POST", "/orders/9/cancel", `{"userId":3}`, 200)))
			call("POST", "/orders", `{"userId":3,"eventId":5,"seatIds":[8]}`, 409)
			call("POST", "/orders", "{", 400)
			call("GET", "/orders/x", "", 400)
			call("GET", "/orders/9?userId=x", "", 400)
			call("GET", "/orders/9", "", 400)
			for _, op := range []string{"cancel", "pay"} {
				call("POST", "/orders/9/"+op, "{", 400)
				call("POST", "/orders/x/"+op, "{}", 400)
				call("POST", "/orders/9/"+op, "{}", 400)
			}
		})
	}
}
