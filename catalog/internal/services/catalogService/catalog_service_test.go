package catalogService

import (
	"context"
	"errors"
	"testing"

	"github.com/DOBROV1K/ticketflow/catalog/internal/models"
	"github.com/stretchr/testify/require"
)

func TestMissingData(t *testing.T) {
	ctx := context.Background()
	service := NewCatalogService(nil, 1, 50)
	_, err := service.CreateHall(ctx, nil)
	require.ErrorIs(t, err, ErrMissingData)
	_, err = service.CreateEvent(ctx, nil)
	require.ErrorIs(t, err, ErrMissingData)
	require.ErrorIs(t, service.UpdateEvent(ctx, nil), ErrMissingData)
	require.ErrorIs(t, service.CreateSeats(ctx, []*models.SeatInfo{{HallID: 1, Row: 1, Number: 1}, nil}), ErrMissingData)
}

type seatLookup struct {
	CatalogStorage
	eventErr error
	hallID   int64
}

func (s *seatLookup) GetEventByID(ctx context.Context, id int64) (*models.EventInfo, error) {
	if s.eventErr != nil {
		return nil, s.eventErr
	}
	return &models.EventInfo{ID: id, HallID: 42}, nil
}

func (s *seatLookup) GetSeatsByHallID(ctx context.Context, hallID int64) ([]*models.SeatInfo, error) {
	s.hallID = hallID
	return []*models.SeatInfo{{HallID: hallID, Row: 1, Number: 2}}, nil
}

func TestGetSeatsByEventID(t *testing.T) {
	storage := &seatLookup{}
	service := NewCatalogService(storage, 1, 50)
	seats, err := service.GetSeatsByEventID(context.Background(), 7)
	require.NoError(t, err)
	require.Equal(t, int64(42), storage.hallID)
	require.Len(t, seats, 1)
	require.Equal(t, int64(2), seats[0].Number)
}

func TestGetSeatsByEventIDStopsOnError(t *testing.T) {
	storage := &seatLookup{eventErr: errors.New("event not found")}
	service := NewCatalogService(storage, 1, 50)
	seats, err := service.GetSeatsByEventID(context.Background(), 7)
	require.ErrorIs(t, err, storage.eventErr)
	require.Nil(t, seats)
	require.Zero(t, storage.hallID)
}
