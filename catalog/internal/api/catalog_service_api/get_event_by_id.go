package catalog_service_api

import (
	"context"

	"github.com/DOBROV1K/ticketflow/catalog/internal/models"
	"github.com/DOBROV1K/ticketflow/catalog/internal/pb/catalog_api"
	proto_models "github.com/DOBROV1K/ticketflow/catalog/internal/pb/models"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func (s *CatalogServiceAPI) GetEventByID(ctx context.Context, req *catalog_api.GetEventByIDRequest) (*catalog_api.GetEventByIDResponse, error) {
	event, err := s.catalogService.GetEventByID(ctx, req.GetId())
	if err != nil {
		return nil, err
	}

	return &catalog_api.GetEventByIDResponse{Event: mapEventResponse(event)}, nil
}

func mapEventResponse(event *models.EventInfo) *proto_models.EventInfoModel {
	return &proto_models.EventInfoModel{
		Id:          event.ID,
		Name:        event.Name,
		Description: event.Description,
		HallId:      event.HallID,
		StartTime:   timestamppb.New(event.StartTime),
		Price:       event.Price,
		Status:      event.Status,
	}
}
