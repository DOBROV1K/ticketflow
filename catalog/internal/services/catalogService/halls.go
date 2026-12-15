package catalogService

import (
	"context"

	"github.com/DOBROV1K/ticketflow/catalog/internal/models"
)

func (s *CatalogService) CreateHall(ctx context.Context, hall *models.HallInfo) (int64, error) {
	if err := s.validateHall(hall); err != nil {
		return 0, err
	}

	return s.catalogStorage.CreateHall(ctx, hall)
}

func (s *CatalogService) GetHallByID(ctx context.Context, id int64) (*models.HallInfo, error) {
	return s.catalogStorage.GetHallByID(ctx, id)
}
