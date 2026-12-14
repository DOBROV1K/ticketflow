package bootstrap

import (
	"context"

	"github.com/DOBROV1K/ticketflow/catalog/config"
	"github.com/DOBROV1K/ticketflow/catalog/internal/services/studentsService"
	"github.com/DOBROV1K/ticketflow/catalog/internal/storage/pgstorage"
)

func InitStudentService(storage *pgstorage.PGstorage, cfg *config.Config) *studentsService.StudentService {

	return studentsService.NewStudentService(context.Background(), storage, cfg.StudentServiceSettings.MinNameLen, cfg.StudentServiceSettings.MaxNameLen)
}
