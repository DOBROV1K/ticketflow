package catalogService

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/DOBROV1K/ticketflow/catalog/internal/models"
	"github.com/stretchr/testify/require"
)

func TestNameLimits(t *testing.T) {
	service := NewCatalogService(nil, 1, 50)
	require.NoError(t, service.validateName("Я"))
	require.NoError(t, service.validateName(strings.Repeat("Я", 50)))
	require.Error(t, service.validateName(strings.Repeat("Я", 51)))
	require.Error(t, service.validateName("  "))
	require.Error(t, NewCatalogService(nil, 2, 10).validateName(" Я "))
}

type eventWriter struct {
	CatalogStorage
	saved *models.EventInfo
}

func (w *eventWriter) CreateEvent(ctx context.Context, event *models.EventInfo) (int64, error) {
	w.saved = event
	return 17, nil
}

func TestCreateEventCallsStorageOnlyAfterValidation(t *testing.T) {
	ctx := context.Background()
	storage := &eventWriter{}
	service := NewCatalogService(storage, 1, 50)
	valid := models.EventInfo{Name: "Выставка", HallID: 1, StartTime: time.Now().Add(time.Hour), Price: 0}
	for _, tc := range []struct {
		name   string
		modify func(*models.EventInfo)
	}{
		{"empty name", func(e *models.EventInfo) { e.Name = " " }},
		{"invalid hall", func(e *models.EventInfo) { e.HallID = 0 }},
		{"negative price", func(e *models.EventInfo) { e.Price = -1 }},
		{"past start", func(e *models.EventInfo) { e.StartTime = time.Now().Add(-time.Hour) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			event := valid
			tc.modify(&event)
			_, err := service.CreateEvent(ctx, &event)
			require.Error(t, err)
			require.Nil(t, storage.saved)
		})
	}
	require.ErrorIs(t, service.UpdateEvent(ctx, &valid), ErrInvalidEventID)
	id, err := service.CreateEvent(ctx, &valid)
	require.NoError(t, err)
	require.Equal(t, int64(17), id)
	require.Equal(t, &valid, storage.saved)
}

func TestInvalidHall(t *testing.T) {
	service := NewCatalogService(nil, 1, 50)
	_, err := service.CreateHall(context.Background(), &models.HallInfo{Name: " ", Address: "Мира, 10"})
	require.Error(t, err)
	_, err = service.CreateHall(context.Background(), &models.HallInfo{Name: "Зал", Address: " "})
	require.Error(t, err)
}

func TestSeatValidation(t *testing.T) {
	service := NewCatalogService(nil, 1, 50)
	seat := &models.SeatInfo{HallID: 1, Row: 1, Number: 1}
	for _, seats := range [][]*models.SeatInfo{
		nil,
		{{HallID: 0, Row: 1, Number: 1}},
		{{HallID: 1, Row: 0, Number: 1}},
		{{HallID: 1, Row: 1, Number: -1}},
		{seat, {HallID: 1, Row: 1, Number: 1}},
	} {
		require.Error(t, service.CreateSeats(context.Background(), seats))
	}
	require.NoError(t, validateSeats([]*models.SeatInfo{seat, {HallID: 2, Row: 1, Number: 1}}))
}
