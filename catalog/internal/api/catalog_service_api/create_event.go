package catalog_service_api

import (
	"context"

	"github.com/DOBROV1K/ticketflow/catalog/internal/models"
	"github.com/DOBROV1K/ticketflow/catalog/internal/pb/catalog_api"
	proto_models "github.com/DOBROV1K/ticketflow/catalog/internal/pb/models"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *CatalogServiceAPI) CreateEvent(ctx context.Context, req *catalog_api.CreateEventRequest) (*catalog_api.CreateEventResponse, error) {
	event, err := mapEvent(req.GetEvent())
	if err != nil {
		return nil, err
	}

	id, err := s.catalogService.CreateEvent(ctx, event)
	if err != nil {
		return nil, err
	}

	return &catalog_api.CreateEventResponse{Id: id}, nil
}

func mapEvent(event *proto_models.EventInputModel) (*models.EventInfo, error) {
	if event == nil {
		return nil, status.Error(codes.InvalidArgument, "не передано мероприятие")
	}

	if err := event.StartTime.CheckValid(); err != nil {
		return nil, status.Error(codes.InvalidArgument, "укажите корректное время начала мероприятия")
	}

	return &models.EventInfo{
		Name:        event.Name,
		Description: event.Description,
		HallID:      event.HallId,
		StartTime:   event.StartTime.AsTime(),
		Price:       event.Price,
		Status:      event.Status,
	}, nil
}
