package pgstorage

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/DOBROV1K/ticketflow/catalog/internal/api/catalog_service_api"
	"github.com/DOBROV1K/ticketflow/catalog/internal/pb/catalog_api"
	proto_models "github.com/DOBROV1K/ticketflow/catalog/internal/pb/models"
	"github.com/DOBROV1K/ticketflow/catalog/internal/services/catalogService"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestCatalogGRPCWithPostgres(t *testing.T) {
	service := catalogService.NewCatalogService(testStorage(t), 1, 50)
	api := catalog_service_api.NewCatalogServiceAPI(service)
	server := grpc.NewServer()
	catalog_api.RegisterCatalogServiceServer(server, api)

	// Передаём gRPC-запросы в памяти, не занимая порт приложения.
	listener := bufconn.Listen(1024 * 1024)
	go server.Serve(listener)
	defer server.Stop()
	conn, err := grpc.NewClient("passthrough:///catalog",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return listener.DialContext(ctx) }))
	require.NoError(t, err)
	defer conn.Close()
	client := catalog_api.NewCatalogServiceClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	hall, err := client.CreateHall(ctx, &catalog_api.CreateHallRequest{Hall: &proto_models.HallInputModel{Name: "Зал", Address: "Мира, 10"}})
	require.NoError(t, err)
	require.Positive(t, hall.Id)
	result, err := client.GetHallByID(ctx, &catalog_api.GetHallByIDRequest{Id: hall.Id})
	require.NoError(t, err)
	require.True(t, proto.Equal(result.Hall, &proto_models.HallInfoModel{Id: hall.Id, Name: "Зал", Address: "Мира, 10"}))

	_, err = client.CreateSeats(ctx, &catalog_api.CreateSeatsRequest{Seats: []*proto_models.SeatInputModel{{HallId: hall.Id, Row: 2, Number: 5}}})
	require.NoError(t, err)
	seats, err := client.GetSeatsByHallID(ctx, &catalog_api.GetSeatsByHallIDRequest{HallId: hall.Id})
	require.NoError(t, err)
	require.Len(t, seats.Seats, 1)
	seat := seats.Seats[0]
	require.Positive(t, seat.Id)
	require.True(t, proto.Equal(seat, &proto_models.SeatInfoModel{Id: seat.Id, HallId: hall.Id, Row: 2, Number: 5}))

	start := timestamppb.New(time.Now().Add(24 * time.Hour).Truncate(time.Second))
	input := &proto_models.EventInputModel{Name: "Концерт", Description: "Джаз", HallId: hall.Id, StartTime: start, Price: 10000, Status: "DRAFT"}
	created, err := client.CreateEvent(ctx, &catalog_api.CreateEventRequest{Event: input})
	require.NoError(t, err)
	require.Positive(t, created.Id)
	event, err := client.GetEventByID(ctx, &catalog_api.GetEventByIDRequest{Id: created.Id})
	require.NoError(t, err)
	expected := &proto_models.EventInfoModel{Id: created.Id, Name: input.Name, Description: input.Description, HallId: hall.Id, StartTime: start, Price: 10000, Status: input.Status}
	require.True(t, proto.Equal(expected, event.Event))

	input.Price = 12000
	_, err = client.UpdateEvent(ctx, &catalog_api.UpdateEventRequest{Id: created.Id, Event: input})
	require.NoError(t, err)
	events, err := client.GetEvents(ctx, &catalog_api.GetEventsRequest{})
	require.NoError(t, err)
	require.Len(t, events.Events, 1)
	expected.Price = input.Price
	require.True(t, proto.Equal(expected, events.Events[0]))

	byEvent, err := client.GetSeatsByEventID(ctx, &catalog_api.GetSeatsByEventIDRequest{EventId: created.Id})
	require.NoError(t, err)
	require.Len(t, byEvent.Seats, 1)
	require.True(t, proto.Equal(seat, byEvent.Seats[0]))
}
