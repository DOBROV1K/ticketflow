package catalogService

import (
	"context"
	"errors"

	"github.com/DOBROV1K/ticketflow/catalog/internal/models"
)

type CatalogStorage interface {
	CreateHall(ctx context.Context, hall *models.HallInfo) (int64, error)
	GetHallByID(ctx context.Context, id int64) (*models.HallInfo, error)

	CreateSeats(ctx context.Context, seats []*models.SeatInfo) error
	GetSeatsByHallID(ctx context.Context, hallID int64) ([]*models.SeatInfo, error)

	CreateEvent(ctx context.Context, event *models.EventInfo) (int64, error)
	GetEventByID(ctx context.Context, id int64) (*models.EventInfo, error)
	GetEvents(ctx context.Context) ([]*models.EventInfo, error)
	UpdateEvent(ctx context.Context, event *models.EventInfo) error
}

var ErrMissingData = errors.New("не переданы данные каталога")

type CatalogService struct {
	catalogStorage CatalogStorage
	minNameLen     int
	maxNameLen     int
}

func NewCatalogService(storage CatalogStorage, minNameLen, maxNameLen int) *CatalogService {
	return &CatalogService{
		catalogStorage: storage,
		minNameLen:     minNameLen,
		maxNameLen:     maxNameLen,
	}
}
