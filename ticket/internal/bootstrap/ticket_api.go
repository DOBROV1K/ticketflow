package bootstrap

import (
	server "github.com/DOBROV1K/ticketflow/ticket/internal/api/ticket_service_api"
	"github.com/DOBROV1K/ticketflow/ticket/internal/services/ticketService"
)

func InitTicketServiceAPI(service *ticketService.TicketService) *server.TicketServiceAPI {
	return server.NewTicketServiceAPI(service)
}
