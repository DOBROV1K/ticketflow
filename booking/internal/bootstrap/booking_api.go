package bootstrap

import (
	server "github.com/DOBROV1K/ticketflow/booking/internal/api/booking_service_api"
	"github.com/DOBROV1K/ticketflow/booking/internal/services/bookingService"
)

func InitBookingServiceAPI(service *bookingService.BookingService) *server.BookingServiceAPI {
	return server.NewBookingServiceAPI(service)
}
