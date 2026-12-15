package bootstrap

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image/png"
	"net"
	"net/url"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/DOBROV1K/ticketflow/ticket/config"
	"github.com/DOBROV1K/ticketflow/ticket/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/segmentio/kafka-go"
	"github.com/stretchr/testify/require"
)

func TestTicketFlow(t *testing.T) {
	if os.Getenv("TICKET_INTEGRATION_TESTS") != "1" {
		t.Skip("requires PostgreSQL and Kafka")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 45*time.Second)
	defer cancel()
	cfg, err := config.LoadConfig("../../config.yaml")
	require.NoError(t, err)
	name := fmt.Sprintf("ticket_test_%d", time.Now().UnixNano())
	db := cfg.Database
	dsn := url.URL{Scheme: "postgres", Host: net.JoinHostPort(db.Host, strconv.Itoa(db.Port)), User: url.UserPassword(db.Username, db.Password), Path: db.DBName, RawQuery: "sslmode=" + db.SSLMode}
	conn, err := pgx.Connect(ctx, dsn.String())
	require.NoError(t, err)
	defer conn.Close(context.Background())
	_, err = conn.Exec(ctx, "CREATE SCHEMA "+name)
	require.NoError(t, err)
	defer func() {
		_, err := conn.Exec(context.Background(), "DROP SCHEMA "+name+" CASCADE")
		require.NoError(t, err)
	}()
	t.Setenv("PGOPTIONS", "-c search_path="+name)
	storage := InitPGStorage(cfg)
	defer storage.Close()
	service := InitTicketService(storage)
	cfg.Kafka.TicketEventTopicName = name
	cfg.Kafka.GroupID = name
	addr := net.JoinHostPort(cfg.Kafka.Host, strconv.Itoa(cfg.Kafka.Port))
	admin := kafka.Client{Addr: kafka.TCP(addr), Timeout: 10 * time.Second}
	response, err := admin.CreateTopics(ctx, &kafka.CreateTopicsRequest{Topics: []kafka.TopicConfig{{Topic: name, NumPartitions: 1, ReplicationFactor: 1}}})
	require.NoError(t, err)
	require.NoError(t, response.Errors[name])
	defer func() {
		res, err := admin.DeleteTopics(context.Background(), &kafka.DeleteTopicsRequest{Topics: []string{name}})
		require.NoError(t, err)
		require.NoError(t, res.Errors[name])
	}()
	consumer := InitOrderPaidConsumer(service, cfg)
	done := make(chan error, 1)
	go func() { done <- consumer.Consume(ctx) }()
	defer func() { cancel(); require.NoError(t, <-done) }()
	writer := kafka.Writer{Addr: kafka.TCP(addr), Topic: name, RequiredAcks: kafka.RequireAll, BatchTimeout: time.Millisecond}
	defer writer.Close()
	send := func(o models.OrderPaid) {
		data, err := json.Marshal(o)
		require.NoError(t, err)
		require.NoError(t, writer.WriteMessages(ctx, kafka.Message{Key: []byte(strconv.FormatInt(o.OrderID, 10)), Value: data}))
	}
	waitOrder := func(id int64, n int) []*models.TicketInfo {
		deadline := time.Now().Add(15 * time.Second)
		for {
			tickets, err := service.GetTicketsByOrderID(ctx, id, 3)
			require.NoError(t, err)
			if len(tickets) == n {
				return tickets
			}
			if time.Now().After(deadline) {
				t.Fatalf("order %d: expected %d tickets, got %d", id, n, len(tickets))
			}
			time.Sleep(100 * time.Millisecond)
		}
	}
	order := models.OrderPaid{OrderID: 12, PaymentID: 2, EventID: 7, UserID: 3, SeatIDs: []int64{8, 5}, Amount: 700, PaidAt: time.Now()}
	require.NoError(t, writer.WriteMessages(ctx, kafka.Message{Value: []byte("bad json")}))
	send(order)
	tickets := waitOrder(12, 2)
	require.Equal(t, int64(5), tickets[0].SeatID)
	require.NotEqual(t, tickets[0].Token, tickets[1].Token)
	for _, ticket := range tickets {
		img, err := png.Decode(bytes.NewReader(ticket.QRCode))
		require.NoError(t, err)
		require.Equal(t, 256, img.Bounds().Dx())
		require.Equal(t, models.Issued, ticket.Status)
	}
	other, err := service.GetTicketsByOrderID(ctx, 12, 99)
	require.NoError(t, err)
	require.Empty(t, other)
	token := tickets[0].Token
	require.ErrorIs(t, service.UseTicket(ctx, 9, token), models.ErrTicketInactive)
	checkTicketAPI(t, service, tickets[0])
	require.ErrorIs(t, service.UseTicket(ctx, 7, token), models.ErrTicketInactive)
	order.SeatIDs = []int64{5, 8}
	send(order)
	conflict := order
	conflict.UserID = 99
	require.ErrorIs(t, service.IssueTickets(ctx, &conflict), models.ErrConflict)
	conflict.OrderID = 13
	conflict.PaymentID = 3
	conflict.SeatIDs = []int64{10, 8}
	require.ErrorIs(t, service.IssueTickets(ctx, &conflict), models.ErrConflict)
	// Следующий заказ в той же партиции подтверждает, что повтор уже обработан.
	conflict.SeatIDs = []int64{10}
	conflict.UserID = 3
	send(conflict)
	waitOrder(13, 1)
	again := waitOrder(12, 2)
	require.Equal(t, tickets[0].ID, again[0].ID)
	require.Equal(t, tickets[0].QRCode, again[0].QRCode)
	require.Equal(t, models.Used, again[0].Status)
	require.Equal(t, tickets[1], again[1])
}
