package bootstrap

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/DOBROV1K/ticketflow/booking/internal/models"
	"github.com/DOBROV1K/ticketflow/booking/internal/pb/catalog_api"
	pb "github.com/DOBROV1K/ticketflow/booking/internal/pb/models"
	"github.com/DOBROV1K/ticketflow/booking/internal/services/bookingService"
	"github.com/segmentio/kafka-go"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type testCatalog struct {
	catalog_api.UnimplementedCatalogServiceServer
}

func (testCatalog) GetEventByID(_ context.Context, req *catalog_api.GetEventByIDRequest) (*catalog_api.GetEventByIDResponse, error) {
	return &catalog_api.GetEventByIDResponse{Event: &pb.EventInfoModel{Id: req.Id, HallId: 4, Price: 350, Status: "PUBLISHED", StartTime: timestamppb.New(time.Now().Add(time.Hour))}}, nil
}

func (testCatalog) GetSeatsByHallID(_ context.Context, req *catalog_api.GetSeatsByHallIDRequest) (*catalog_api.GetSeatsByHallIDResponse, error) {
	return &catalog_api.GetSeatsByHallIDResponse{Seats: []*pb.SeatInfoModel{{Id: 1, HallId: req.HallId}, {Id: 2, HallId: req.HallId}}}, nil
}

type offlineProducer struct{}

func (offlineProducer) PublishOrderPaid(context.Context, models.OrderPaid) error {
	return errors.New("kafka offline")
}

func TestBookingFlow(t *testing.T) {
	cfg := bookingConfig(t)
	pg := testBookingStorage(t, cfg)
	r := InitRedis(cfg)
	defer r.Close()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	server := grpc.NewServer()
	catalog_api.RegisterCatalogServiceServer(server, testCatalog{})
	go server.Serve(listener)
	defer server.Stop()
	cfg.Clients.CatalogAddr = listener.Addr().String()
	client := InitCatalogClient(cfg)
	defer client.Close()
	service := bookingService.NewBookingService(pg, r, client, offlineProducer{}, 4)
	ctx := t.Context()
	event := time.Now().UnixNano()
	_, err = service.CreateOrder(ctx, 1, event, []int64{3})
	require.ErrorIs(t, err, bookingService.ErrSeatNotFound)
	id, err := service.CreateOrder(ctx, 1, event, []int64{1, 2})
	require.NoError(t, err)
	_, err = service.CreateOrder(ctx, 2, event, []int64{2})
	require.ErrorIs(t, err, models.ErrSeatTaken)
	require.ErrorIs(t, service.CancelOrder(ctx, id, 2), bookingService.ErrNotOwner)
	require.NoError(t, service.CancelOrder(ctx, id, 1))
	_, err = service.PayOrder(ctx, id, 1)
	require.ErrorIs(t, err, models.ErrOrderInactive)
	id, err = service.CreateOrder(ctx, 2, event, []int64{1, 2})
	require.NoError(t, err)
	p, err := service.PayOrder(ctx, id, 2)
	require.ErrorIs(t, err, bookingService.ErrPublicationPending)
	require.Equal(t, int64(700), p.Amount)
	require.False(t, p.Published)
	_, err = service.CreateOrder(ctx, 3, event, []int64{1})
	require.ErrorIs(t, err, models.ErrSeatTaken)
	if os.Getenv("BOOKING_KAFKA_TESTS") != "1" {
		return
	}

	addr := net.JoinHostPort(cfg.Kafka.Host, strconv.Itoa(cfg.Kafka.Port))
	topic := fmt.Sprintf("booking_test_%d", event)
	cfg.Kafka.TicketEventTopicName = topic
	admin := kafka.Client{Addr: kafka.TCP(addr), Timeout: 10 * time.Second}
	response, err := admin.CreateTopics(ctx, &kafka.CreateTopicsRequest{Topics: []kafka.TopicConfig{{Topic: topic, NumPartitions: 1, ReplicationFactor: 1}}})
	require.NoError(t, err)
	require.NoError(t, response.Errors[topic])
	defer func() {
		res, err := admin.DeleteTopics(context.Background(), &kafka.DeleteTopicsRequest{Topics: []string{topic}})
		require.NoError(t, err)
		require.NoError(t, res.Errors[topic])
	}()
	producer := InitTicketProducer(cfg)
	defer producer.Close()
	service = InitBookingService(pg, r, client, producer, cfg)
	paid, err := service.PayOrder(ctx, id, 2)
	require.NoError(t, err)
	require.Equal(t, p.ID, paid.ID)
	require.True(t, paid.Published)
	again, err := service.PayOrder(ctx, id, 2)
	require.NoError(t, err)
	require.Equal(t, paid, again)
	reader := kafka.NewReader(kafka.ReaderConfig{Brokers: []string{addr}, Topic: topic, Partition: 0, MaxWait: time.Second})
	defer reader.Close()
	readCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	msg, err := reader.ReadMessage(readCtx)
	require.NoError(t, err)
	require.Equal(t, strconv.FormatInt(id, 10), string(msg.Key))
	var data models.OrderPaid
	require.NoError(t, json.Unmarshal(msg.Value, &data))
	require.Equal(t, models.OrderPaid{OrderID: id, PaymentID: p.ID, UserID: 2, EventID: event, Amount: 700, SeatIDs: []int64{1, 2}, PaidAt: p.PaidAt}, data)
}
