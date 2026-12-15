package catalog_service_api

import (
	"context"

	"github.com/DOBROV1K/ticketflow/catalog/internal/models"
	"github.com/DOBROV1K/ticketflow/catalog/internal/pb/catalog_api"
	proto_models "github.com/DOBROV1K/ticketflow/catalog/internal/pb/models"
	"github.com/samber/lo"
)

func (s *CatalogServiceAPI) CreateSeats(ctx context.Context, req *catalog_api.CreateSeatsRequest) (*catalog_api.CreateSeatsResponse, error) {
	seats := lo.Map(req.GetSeats(), func(seat *proto_models.SeatInputModel, _ int) *models.SeatInfo {
		if seat == nil {
			return nil
		}

		return &models.SeatInfo{
			HallID: seat.HallId,
			Row:    seat.Row,
			Number: seat.Number,
		}
	})
	err := s.catalogService.CreateSeats(ctx, seats)
	if err != nil {
		return nil, err
	}

	return &catalog_api.CreateSeatsResponse{}, nil
}
