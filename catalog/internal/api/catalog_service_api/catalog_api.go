package catalog_service_api

import (
	"context"

	"github.com/DOBROV1K/ticketflow/catalog/internal/models"
	"github.com/DOBROV1K/ticketflow/catalog/internal/pb/catalog_api"
)

type catalogService interface {
	CreateEvent(ctx context.Context, event *models.EventInfo) (int64, error)
	GetEventByID(ctx context.Context, id int64) (*models.EventInfo, error)
	GetEvents(ctx context.Context) ([]*models.EventInfo, error)
	UpdateEvent(ctx context.Context, event *models.EventInfo) error

	CreateHall(ctx context.Context, hall *models.HallInfo) (int64, error)
	GetHallByID(ctx context.Context, id int64) (*models.HallInfo, error)

	CreateSeats(ctx context.Context, seats []*models.SeatInfo) error
	GetSeatsByHallID(ctx context.Context, hallID int64) ([]*models.SeatInfo, error)
	GetSeatsByEventID(ctx context.Context, eventID int64) ([]*models.SeatInfo, error)
}

// CatalogServiceAPI реализует gRPC-интерфейс CatalogServiceServer.
type CatalogServiceAPI struct {
	catalog_api.UnimplementedCatalogServiceServer
	catalogService catalogService
}

func NewCatalogServiceAPI(catalogService catalogService) *CatalogServiceAPI {
	return &CatalogServiceAPI{catalogService: catalogService}
}
