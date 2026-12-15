package catalog_service_api_test

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DOBROV1K/ticketflow/catalog/internal/bootstrap"
	"github.com/DOBROV1K/ticketflow/catalog/internal/models"
	"github.com/DOBROV1K/ticketflow/catalog/internal/pb/catalog_api"
	"github.com/DOBROV1K/ticketflow/catalog/internal/services/catalogService"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

type catalogStorageMock struct {
	hall  models.HallInfo
	event models.EventInfo
	seats []*models.SeatInfo
	err   error
}

func (m *catalogStorageMock) CreateHall(_ context.Context, hall *models.HallInfo) (int64, error) {
	if m.err != nil {
		return 0, m.err
	}
	m.hall = *hall
	m.hall.ID = 4
	return m.hall.ID, nil
}
func (m *catalogStorageMock) GetHallByID(_ context.Context, id int64) (*models.HallInfo, error) {
	if m.err != nil {
		return nil, m.err
	}
	if id != m.hall.ID {
		return nil, status.Error(codes.NotFound, "hall")
	}
	return &m.hall, nil
}
func (m *catalogStorageMock) CreateEvent(_ context.Context, event *models.EventInfo) (int64, error) {
	if m.err != nil {
		return 0, m.err
	}
	m.event = *event
	m.event.ID = 7
	return m.event.ID, nil
}
func (m *catalogStorageMock) UpdateEvent(_ context.Context, event *models.EventInfo) error {
	if m.err != nil {
		return m.err
	}
	if event.ID != m.event.ID {
		return status.Error(codes.NotFound, "event")
	}
	m.event = *event
	return nil
}
func (m *catalogStorageMock) GetEventByID(_ context.Context, id int64) (*models.EventInfo, error) {
	if m.err != nil {
		return nil, m.err
	}
	if id != m.event.ID {
		return nil, status.Error(codes.NotFound, "event")
	}
	return &m.event, nil
}
func (m *catalogStorageMock) GetEvents(context.Context) ([]*models.EventInfo, error) {
	if m.err != nil {
		return nil, m.err
	}
	if m.event.ID == 0 {
		return nil, nil
	}
	return []*models.EventInfo{&m.event}, nil
}
func (m *catalogStorageMock) CreateSeats(_ context.Context, seats []*models.SeatInfo) error {
	if m.err != nil {
		return m.err
	}
	for i, seat := range seats {
		seat.ID = int64(i + 1)
	}
	m.seats = seats
	return nil
}
func (m *catalogStorageMock) GetSeatsByHallID(_ context.Context, id int64) ([]*models.SeatInfo, error) {
	if m.err != nil {
		return nil, m.err
	}
	if id != m.hall.ID {
		return nil, status.Error(codes.NotFound, "hall")
	}
	return m.seats, nil
}

type CatalogGatewaySuite struct {
	suite.Suite
	remote  bool
	storage *catalogStorageMock
	mux     *runtime.ServeMux
}

func TestCatalogGateway(t *testing.T) {
	t.Run("direct", func(t *testing.T) { suite.Run(t, &CatalogGatewaySuite{}) })
	t.Run("grpc", func(t *testing.T) { suite.Run(t, &CatalogGatewaySuite{remote: true}) })
}

func (s *CatalogGatewaySuite) SetupTest() {
	s.storage = &catalogStorageMock{}
	api := bootstrap.InitCatalogServiceAPI(catalogService.NewCatalogService(s.storage, 1, 50))
	s.mux = runtime.NewServeMux()
	ctx := s.T().Context()
	if !s.remote {
		s.Require().NoError(catalog_api.RegisterCatalogServiceHandlerServer(ctx, s.mux, api))
		return
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	s.Require().NoError(err)
	server := grpc.NewServer(grpc.UnaryInterceptor(func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		if !strings.HasPrefix(info.FullMethod, "/catalog.service.v1.CatalogService/") {
			return nil, status.Error(codes.Unimplemented, info.FullMethod)
		}
		return handler(ctx, req)
	}))
	catalog_api.RegisterCatalogServiceServer(server, api)
	go server.Serve(listener)
	s.T().Cleanup(server.Stop)
	opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}
	s.Require().NoError(catalog_api.RegisterCatalogServiceHandlerFromEndpoint(ctx, s.mux, listener.Addr().String(), opts))
}

func (s *CatalogGatewaySuite) request(method, path, body string, want int) string {
	s.T().Helper()
	ctx, cancel := context.WithTimeout(s.T().Context(), 5*time.Second)
	defer cancel()
	req := httptest.NewRequestWithContext(ctx, method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	s.mux.ServeHTTP(rec, req)
	require.Equal(s.T(), want, rec.Code, "%s %s: %s", method, path, rec.Body)
	return rec.Body.String()
}

const hallJSON = `{"name":"Зал","address":"Мира, 10"}`
const seatsJSON = `{"seats":[{"hallId":"4","row":"2","number":"5"}]}`

func eventJSON(price int) string {
	return fmt.Sprintf(`{"name":"Джаз","description":"Концерт","hallId":"4","startTime":"2099-05-01T10:00:00Z","price":"%d","status":"DRAFT"}`, price)
}

func (s *CatalogGatewaySuite) TestCatalog() {
	s.Require().JSONEq(`{"events":[]}`, s.request("GET", "/events", "", 200))
	s.Require().JSONEq(`{"id":"4"}`, s.request("POST", "/halls", hallJSON, 200))
	s.Require().JSONEq(`{"hall":{"id":"4","name":"Зал","address":"Мира, 10"}}`, s.request("GET", "/halls/4", "", 200))
	s.Require().JSONEq(`{}`, s.request("POST", "/seats", seatsJSON, 200))
	s.Require().JSONEq(`{"id":"7"}`, s.request("POST", "/events", eventJSON(100), 200))
	s.Require().JSONEq(`{"event":{"id":"7","name":"Джаз","description":"Концерт","hallId":"4","startTime":"2099-05-01T10:00:00Z","price":"100","status":"DRAFT"}}`, s.request("GET", "/events/7", "", 200))
	s.Require().JSONEq(`{}`, s.request("PUT", "/events/7", eventJSON(200), 200))
	s.Require().JSONEq(`{"events":[{"id":"7","name":"Джаз","description":"Концерт","hallId":"4","startTime":"2099-05-01T10:00:00Z","price":"200","status":"DRAFT"}]}`, s.request("GET", "/events", "", 200))
	for _, path := range []string{"/events/7/seats", "/halls/4/seats"} {
		s.Require().JSONEq(`{"seats":[{"id":"1","hallId":"4","row":"2","number":"5"}]}`, s.request("GET", path, "", 200))
	}
}

func (s *CatalogGatewaySuite) TestInvalidRequests() {
	for _, path := range []string{"/events/x", "/halls/x", "/events/x/seats", "/halls/x/seats"} {
		s.request("GET", path, "", http.StatusBadRequest)
	}
	for _, path := range []string{"/halls", "/events", "/seats"} {
		s.request("POST", path, "{", http.StatusBadRequest)
	}
	s.request("PUT", "/events/7", "{", http.StatusBadRequest)
	s.request("PUT", "/events/x", eventJSON(100), http.StatusBadRequest)
	s.request("POST", "/events", "{}", http.StatusBadRequest)
	s.request("GET", "/events/99", "", http.StatusNotFound)
	s.request("GET", "/halls/99", "", http.StatusNotFound)
}

func (s *CatalogGatewaySuite) TestServiceUnavailable() {
	s.storage.err = status.Error(codes.Unavailable, "catalog unavailable")
	for _, path := range []string{"/events", "/events/7", "/halls/4", "/events/7/seats", "/halls/4/seats"} {
		s.request("GET", path, "", http.StatusServiceUnavailable)
	}
	s.request("POST", "/events", eventJSON(100), http.StatusServiceUnavailable)
	s.request("PUT", "/events/7", eventJSON(100), http.StatusServiceUnavailable)
	s.request("POST", "/halls", hallJSON, http.StatusServiceUnavailable)
	s.request("POST", "/seats", seatsJSON, http.StatusServiceUnavailable)
}
