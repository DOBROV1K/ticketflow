package catalog_service_api

import (
	"context"

	"github.com/DOBROV1K/ticketflow/catalog/internal/pb/catalog_api"
	proto_models "github.com/DOBROV1K/ticketflow/catalog/internal/pb/models"
)

func (s *CatalogServiceAPI) GetHallByID(ctx context.Context, req *catalog_api.GetHallByIDRequest) (*catalog_api.GetHallByIDResponse, error) {
	hall, err := s.catalogService.GetHallByID(ctx, req.GetId())
	if err != nil {
		return nil, err
	}

	return &catalog_api.GetHallByIDResponse{Hall: &proto_models.HallInfoModel{
		Id:      hall.ID,
		Name:    hall.Name,
		Address: hall.Address,
	}}, nil
}
