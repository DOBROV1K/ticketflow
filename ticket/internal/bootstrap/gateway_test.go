package bootstrap

import (
	"bytes"
	"context"
	"fmt"
	"image/png"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DOBROV1K/ticketflow/ticket/internal/models"
	pb "github.com/DOBROV1K/ticketflow/ticket/internal/pb/ticket_api"
	"github.com/DOBROV1K/ticketflow/ticket/internal/services/ticketService"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/qrcode"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/encoding/protojson"
)

func checkTicketAPI(t *testing.T, service *ticketService.TicketService, ticket *models.TicketInfo) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	api := InitTicketServiceAPI(service)
	t.Setenv("swaggerPath", "../pb/swagger/ticket_api/ticket.swagger.json")
	gl, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer gl.Close()
	hl, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer hl.Close()
	done := make(chan error, 1)
	go func() { done <- serve(ctx, api, gl, hl) }()
	defer func() { cancel(); require.NoError(t, <-done) }()
	conn, err := grpc.NewClient(gl.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	require.NoError(t, err)
	defer conn.Close()
	client := pb.NewTicketServiceClient(conn)
	list, err := client.GetTicketsByOrderID(ctx, &pb.GetTicketsByOrderIDRequest{OrderId: ticket.OrderID, UserId: ticket.UserID}, grpc.WaitForReady(true))
	require.NoError(t, err)
	require.Len(t, list.GetTickets(), 2)
	first := list.Tickets[0]
	require.Equal(t, ticket.ID, first.GetId())
	require.Equal(t, ticket.OrderID, first.GetOrderId())
	require.Equal(t, ticket.SeatID, first.GetSeatId())
	require.Equal(t, ticket.EventID, first.GetEventId())
	require.Equal(t, models.Issued, first.GetStatus())
	require.True(t, ticket.IssuedAt.Equal(first.GetIssuedAt().AsTime()))

	mux := runtime.NewServeMux()
	require.NoError(t, pb.RegisterTicketServiceHandlerServer(ctx, mux, api))
	direct := httptest.NewServer(mux)
	defer direct.Close()
	remote := "http://" + hl.Addr().String()
	call := func(base, path, body string, want int) []byte {
		t.Helper()
		method := "GET"
		if body != "" {
			method = "POST"
		}
		req, err := http.NewRequestWithContext(ctx, method, base+path, strings.NewReader(body))
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")
		res, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		defer res.Body.Close()
		data, err := io.ReadAll(res.Body)
		require.NoError(t, err)
		require.Equal(t, want, res.StatusCode, path)
		if strings.Contains(path, "/qr") && want == 200 {
			require.Equal(t, "image/png", res.Header.Get("Content-Type"))
			if base == remote {
				require.Equal(t, "no-store", res.Header.Get("Cache-Control"))
			}
		}
		return data
	}
	require.Contains(t, string(call(remote, "/docs/index.html", "", 200)), "Swagger UI")
	require.Contains(t, string(call(remote, "/swagger.json", "", 200)), "image/png")
	qrPath := fmt.Sprintf("/tickets/%d/qr?userId=3", ticket.ID)
	for _, base := range []string{direct.URL, remote} {
		data := call(base, "/orders/12/tickets?userId=3", "", 200)
		require.NotContains(t, string(data), ticket.Token)
		var response pb.GetTicketsByOrderIDResponse
		require.NoError(t, protojson.Unmarshal(data, &response))
		require.Len(t, response.Tickets, 2)
		require.Equal(t, ticket.ID, response.Tickets[0].Id)
		require.Equal(t, ticket.QRCode, call(base, qrPath, "", 200))
		call(base, fmt.Sprintf("/tickets/%d/qr?userId=99", ticket.ID), "", 404)
		for _, path := range []string{"/orders/x/tickets", "/orders/12/tickets?userId=x", "/orders/12/tickets", "/tickets/x/qr", "/tickets/1/qr?userId=x", "/tickets/1/qr"} {
			call(base, path, "", 400)
		}
		call(base, "/tickets/use", "{", 400)
		call(base, "/tickets/use", "{}", 400)
		call(base, "/tickets/use", `{"eventId":7,"token":"wrong"}`, 404)
	}

	img, err := png.Decode(bytes.NewReader(call(remote, qrPath, "", 200)))
	require.NoError(t, err)
	bitmap, err := gozxing.NewBinaryBitmapFromImage(img)
	require.NoError(t, err)
	result, err := qrcode.NewQRCodeReader().Decode(bitmap, nil)
	require.NoError(t, err)
	require.Equal(t, ticket.Token, result.GetText())
	body := fmt.Sprintf(`{"eventId":"%d","token":%q}`, ticket.EventID, result.GetText())
	var used pb.UseTicketResponse
	require.NoError(t, protojson.Unmarshal(call(remote, "/tickets/use", body, 200), &used))
	require.Equal(t, models.Used, used.GetStatus())
	call(remote, "/tickets/use", body, 404)
	call(remote, qrPath, "", 404)
}
