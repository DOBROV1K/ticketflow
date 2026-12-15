package catalog

import (
	"context"
	"net"
	"testing"
	"time"

	api "github.com/DOBROV1K/ticketflow/booking/internal/pb/catalog_api"
	pb "github.com/DOBROV1K/ticketflow/booking/internal/pb/models"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// Проверяем, что клиент и сервер одинаково передают идентификаторы, время, цену и схему зала.
func TestCatalogContract(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	start := timestamppb.New(time.Now().Add(time.Hour))
	hall := &pb.HallInfoModel{Id: 42, Name: "Зал", Address: "Мира, 10"}
	seat := &pb.SeatInfoModel{Id: 71, HallId: 42, Row: 2, Number: 3}
	event := &pb.EventInfoModel{Id: 99, HallId: 42, StartTime: start, Name: "Джаз", Description: "Концерт", Status: "PUBLISHED", Price: 12345}
	requests := make(chan proto.Message, 1)
	replies := map[string]proto.Message{
		"/catalog.service.v1.CatalogService/CreateHall":        &api.CreateHallResponse{Id: 42},
		"/catalog.service.v1.CatalogService/GetHallByID":       &api.GetHallByIDResponse{Hall: hall},
		"/catalog.service.v1.CatalogService/CreateSeats":       &api.CreateSeatsResponse{},
		"/catalog.service.v1.CatalogService/CreateEvent":       &api.CreateEventResponse{Id: 99},
		"/catalog.service.v1.CatalogService/UpdateEvent":       &api.UpdateEventResponse{},
		"/catalog.service.v1.CatalogService/GetEvents":         &api.GetEventsResponse{Events: []*pb.EventInfoModel{event}},
		"/catalog.service.v1.CatalogService/GetEventByID":      &api.GetEventByIDResponse{Event: event},
		"/catalog.service.v1.CatalogService/GetSeatsByHallID":  &api.GetSeatsByHallIDResponse{Seats: []*pb.SeatInfoModel{seat}},
		"/catalog.service.v1.CatalogService/GetSeatsByEventID": &api.GetSeatsByEventIDResponse{Seats: []*pb.SeatInfoModel{seat}},
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	server := grpc.NewServer(grpc.UnaryInterceptor(func(ctx context.Context, req any, info *grpc.UnaryServerInfo, _ grpc.UnaryHandler) (any, error) {
		reply, ok := replies[info.FullMethod]
		if !ok {
			return nil, status.Error(codes.Unimplemented, info.FullMethod)
		}
		requests <- req.(proto.Message)
		return reply, nil
	}))
	api.RegisterCatalogServiceServer(server, api.UnimplementedCatalogServiceServer{})
	go server.Serve(listener)
	defer server.Stop()
	client, err := NewClient(listener.Addr().String())
	require.NoError(t, err)
	defer client.Close()
	c := client.api

	createdHall, err := c.CreateHall(ctx, &api.CreateHallRequest{Hall: &pb.HallInputModel{Name: hall.Name, Address: hall.Address}})
	require.NoError(t, err)
	inputHall := (<-requests).(*api.CreateHallRequest).GetHall()
	result, err := c.GetHallByID(ctx, &api.GetHallByIDRequest{Id: createdHall.GetId()})
	require.NoError(t, err)
	require.Equal(t, result.GetHall().GetId(), (<-requests).(*api.GetHallByIDRequest).GetId())
	require.Equal(t, inputHall.GetName(), result.Hall.GetName())
	require.Equal(t, inputHall.GetAddress(), result.Hall.GetAddress())

	_, err = c.CreateSeats(ctx, &api.CreateSeatsRequest{Seats: []*pb.SeatInputModel{{HallId: createdHall.Id, Row: 2, Number: 3}}})
	require.NoError(t, err)
	inputSeat := (<-requests).(*api.CreateSeatsRequest).GetSeats()[0]
	byHall, err := c.GetSeatsByHallID(ctx, &api.GetSeatsByHallIDRequest{HallId: inputSeat.GetHallId()})
	require.NoError(t, err)
	require.Equal(t, createdHall.Id, (<-requests).(*api.GetSeatsByHallIDRequest).GetHallId())
	require.Equal(t, inputSeat.GetRow(), byHall.GetSeats()[0].GetRow())
	require.Equal(t, inputSeat.GetNumber(), byHall.Seats[0].GetNumber())

	input := &pb.EventInputModel{HallId: createdHall.Id, Name: event.Name, Description: event.Description, Price: 10000, Status: "DRAFT", StartTime: start}
	created, err := c.CreateEvent(ctx, &api.CreateEventRequest{Event: input})
	require.NoError(t, err)
	draft := (<-requests).(*api.CreateEventRequest).GetEvent()
	require.Equal(t, "DRAFT", draft.GetStatus())
	input.Status = "PUBLISHED"
	input.Price = 12345
	_, err = c.UpdateEvent(ctx, &api.UpdateEventRequest{Id: created.GetId(), Event: input})
	require.NoError(t, err)
	update := (<-requests).(*api.UpdateEventRequest)
	list, err := c.GetEvents(ctx, &api.GetEventsRequest{})
	require.NoError(t, err)
	require.IsType(t, &api.GetEventsRequest{}, <-requests)
	require.Len(t, list.GetEvents(), 1)
	detail, err := c.GetEventByID(ctx, &api.GetEventByIDRequest{Id: update.GetId()})
	require.NoError(t, err)
	require.Equal(t, created.Id, (<-requests).(*api.GetEventByIDRequest).GetId())
	got := detail.GetEvent()
	require.True(t, proto.Equal(list.Events[0], got))
	require.Equal(t, draft.GetName(), got.GetName())
	require.Equal(t, draft.GetDescription(), got.GetDescription())
	require.Equal(t, draft.GetHallId(), got.GetHallId())
	require.True(t, proto.Equal(draft.GetStartTime(), got.GetStartTime()))
	require.Equal(t, update.GetEvent().GetPrice(), got.GetPrice())
	require.Equal(t, update.Event.GetStatus(), got.GetStatus())
	byEvent, err := c.GetSeatsByEventID(ctx, &api.GetSeatsByEventIDRequest{EventId: got.GetId()})
	require.NoError(t, err)
	require.Equal(t, created.Id, (<-requests).(*api.GetSeatsByEventIDRequest).GetEventId())
	require.Len(t, byEvent.GetSeats(), 1)
	require.True(t, proto.Equal(byHall.Seats[0], byEvent.Seats[0]))
}
