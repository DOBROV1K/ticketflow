package catalog_service_api

import (
	"context"

	"github.com/DOBROV1K/ticketflow/catalog/internal/pb/catalog_api"
)

func (s *CatalogServiceAPI) GetSeatsByEventID(ctx context.Context, req *catalog_api.GetSeatsByEventIDRequest) (*catalog_api.GetSeatsByEventIDResponse, error) {
	seats, err := s.catalogService.GetSeatsByEventID(ctx, req.GetEventId())
	if err != nil {
		return nil, err
	}

	return &catalog_api.GetSeatsByEventIDResponse{Seats: mapSeatsResponse(seats)}, nil
}
