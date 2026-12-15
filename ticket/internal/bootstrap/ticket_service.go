package bootstrap

import (
	"github.com/DOBROV1K/ticketflow/ticket/internal/services/ticketService"
	"github.com/DOBROV1K/ticketflow/ticket/internal/storage/pgstorage"
)

func InitTicketService(storage *pgstorage.PGstorage) *ticketService.TicketService {
	return ticketService.NewTicketService(storage)
}
