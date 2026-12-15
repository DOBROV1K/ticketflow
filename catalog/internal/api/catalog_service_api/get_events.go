package catalog_service_api

import (
	"context"

	"github.com/DOBROV1K/ticketflow/catalog/internal/models"
	"github.com/DOBROV1K/ticketflow/catalog/internal/pb/catalog_api"
	proto_models "github.com/DOBROV1K/ticketflow/catalog/internal/pb/models"
	"github.com/samber/lo"
)

func (s *CatalogServiceAPI) GetEvents(ctx context.Context, req *catalog_api.GetEventsRequest) (*catalog_api.GetEventsResponse, error) {
	events, err := s.catalogService.GetEvents(ctx)
	if err != nil {
		return nil, err
	}

	return &catalog_api.GetEventsResponse{Events: lo.Map(events, func(event *models.EventInfo, _ int) *proto_models.EventInfoModel {
		return mapEventResponse(event)
	})}, nil
}
