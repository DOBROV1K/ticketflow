package catalogService

import (
	"context"

	"github.com/DOBROV1K/ticketflow/catalog/internal/models"
)

func (s *CatalogService) CreateEvent(ctx context.Context, event *models.EventInfo) (int64, error) {
	if err := s.validateEvent(event); err != nil {
		return 0, err
	}

	return s.catalogStorage.CreateEvent(ctx, event)
}

func (s *CatalogService) GetEventByID(ctx context.Context, id int64) (*models.EventInfo, error) {
	return s.catalogStorage.GetEventByID(ctx, id)
}

func (s *CatalogService) GetEvents(ctx context.Context) ([]*models.EventInfo, error) {
	return s.catalogStorage.GetEvents(ctx)
}

func (s *CatalogService) UpdateEvent(ctx context.Context, event *models.EventInfo) error {
	if err := s.validateEvent(event); err != nil {
		return err
	}

	if event.ID <= 0 {
		return ErrInvalidEventID
	}

	return s.catalogStorage.UpdateEvent(ctx, event)
}
