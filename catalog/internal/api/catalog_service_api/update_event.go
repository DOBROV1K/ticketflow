package catalog_service_api

import (
	"context"

	"github.com/DOBROV1K/ticketflow/catalog/internal/pb/catalog_api"
)

func (s *CatalogServiceAPI) UpdateEvent(ctx context.Context, req *catalog_api.UpdateEventRequest) (*catalog_api.UpdateEventResponse, error) {
	event, err := mapEvent(req.GetEvent())
	if err != nil {
		return nil, err
	}

	event.ID = req.GetId()
	err = s.catalogService.UpdateEvent(ctx, event)
	if err != nil {
		return nil, err
	}

	return &catalog_api.UpdateEventResponse{}, nil
}
