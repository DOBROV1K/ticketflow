package catalog_service_api

import (
	"context"

	"github.com/DOBROV1K/ticketflow/catalog/internal/models"
	"github.com/DOBROV1K/ticketflow/catalog/internal/pb/catalog_api"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *CatalogServiceAPI) CreateHall(ctx context.Context, req *catalog_api.CreateHallRequest) (*catalog_api.CreateHallResponse, error) {
	hall := req.GetHall()
	if hall == nil {
		return nil, status.Error(codes.InvalidArgument, "не передан зал")
	}

	id, err := s.catalogService.CreateHall(ctx, &models.HallInfo{
		Name:    hall.Name,
		Address: hall.Address,
	})
	if err != nil {
		return nil, err
	}

	return &catalog_api.CreateHallResponse{Id: id}, nil
}
