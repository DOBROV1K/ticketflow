package catalog_service_api

import (
	"context"
	"testing"

	"github.com/DOBROV1K/ticketflow/catalog/internal/pb/catalog_api"
	proto_models "github.com/DOBROV1K/ticketflow/catalog/internal/pb/models"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestInvalidInput(t *testing.T) {
	// Ошибка формата должна обнаруживаться до вызова сервиса.
	api := NewCatalogServiceAPI(nil)
	ctx := context.Background()
	for _, event := range []*proto_models.EventInputModel{nil, {}, {StartTime: &timestamppb.Timestamp{Nanos: -1}}} {
		_, err := api.CreateEvent(ctx, &catalog_api.CreateEventRequest{Event: event})
		require.Equal(t, codes.InvalidArgument, status.Code(err))
		_, err = api.UpdateEvent(ctx, &catalog_api.UpdateEventRequest{Id: 1, Event: event})
		require.Equal(t, codes.InvalidArgument, status.Code(err))
	}
	_, err := api.CreateHall(ctx, &catalog_api.CreateHallRequest{})
	require.Equal(t, codes.InvalidArgument, status.Code(err))
}
