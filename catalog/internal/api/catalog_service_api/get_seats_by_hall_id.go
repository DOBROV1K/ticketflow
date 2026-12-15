package catalog_service_api

import (
	"context"

	"github.com/DOBROV1K/ticketflow/catalog/internal/models"
	"github.com/DOBROV1K/ticketflow/catalog/internal/pb/catalog_api"
	proto_models "github.com/DOBROV1K/ticketflow/catalog/internal/pb/models"
	"github.com/samber/lo"
)

func (s *CatalogServiceAPI) GetSeatsByHallID(ctx context.Context, req *catalog_api.GetSeatsByHallIDRequest) (*catalog_api.GetSeatsByHallIDResponse, error) {
	seats, err := s.catalogService.GetSeatsByHallID(ctx, req.GetHallId())
	if err != nil {
		return nil, err
	}

	return &catalog_api.GetSeatsByHallIDResponse{Seats: mapSeatsResponse(seats)}, nil
}

func mapSeatsResponse(seats []*models.SeatInfo) []*proto_models.SeatInfoModel {
	return lo.Map(seats, func(seat *models.SeatInfo, _ int) *proto_models.SeatInfoModel {
		return &proto_models.SeatInfoModel{
			Id:     seat.ID,
			HallId: seat.HallID,
			Row:    seat.Row,
			Number: seat.Number,
		}
	})
}
