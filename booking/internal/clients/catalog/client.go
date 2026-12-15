package catalog

import (
	"context"
	"fmt"
	"time"

	"github.com/DOBROV1K/ticketflow/booking/internal/models"
	"github.com/DOBROV1K/ticketflow/booking/internal/pb/catalog_api"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Client struct {
	conn *grpc.ClientConn
	api  catalog_api.CatalogServiceClient
}

func NewClient(addr string) (*Client, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}

	return &Client{conn: conn, api: catalog_api.NewCatalogServiceClient(conn)}, nil
}

func (c *Client) Close() error { return c.conn.Close() }

func (c *Client) GetEvent(ctx context.Context, id int64) (*models.EventInfo, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	response, err := c.api.GetEventByID(ctx, &catalog_api.GetEventByIDRequest{Id: id})
	if err != nil {
		return nil, fmt.Errorf("Catalog.GetEventByID: %w", err)
	}

	event := response.GetEvent()
	if event.GetId() != id || event.GetHallId() <= 0 || event.GetStartTime().CheckValid() != nil {
		return nil, fmt.Errorf("некорректное мероприятие %d в Catalog", id)
	}

	seats, err := c.api.GetSeatsByHallID(ctx, &catalog_api.GetSeatsByHallIDRequest{HallId: event.GetHallId()})
	if err != nil {
		return nil, fmt.Errorf("Catalog.GetSeatsByHallID: %w", err)
	}

	ids := make(map[int64]bool, len(seats.GetSeats()))

	for _, seat := range seats.GetSeats() {
		if seat.GetHallId() == event.GetHallId() {
			ids[seat.GetId()] = true
		}
	}

	return &models.EventInfo{ID: id, Price: event.GetPrice(), Status: event.GetStatus(), StartTime: event.GetStartTime().AsTime(), SeatIDs: ids}, nil
}
