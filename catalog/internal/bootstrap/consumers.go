package bootstrap

import (
	"fmt"

	"github.com/DOBROV1K/ticketflow/catalog/config"
	studentsinfoupsertconsumer "github.com/DOBROV1K/ticketflow/catalog/internal/consumer/students_Info_upsert_consumer"
	studentsinfoprocessor "github.com/DOBROV1K/ticketflow/catalog/internal/services/processors/students_info_processor"
)

func InitStudentInfoUpsertConsumer(cfg *config.Config, studentsInfoProcessor *studentsinfoprocessor.StudentsInfoProcessor) *studentsinfoupsertconsumer.StudentInfoUpsertConsumer {
	kafkaBrockers := []string{fmt.Sprintf("%v:%v", cfg.Kafka.Host, cfg.Kafka.Port)}
	return studentsinfoupsertconsumer.NewStudentInfoUpsertConsumer(studentsInfoProcessor, kafkaBrockers, cfg.Kafka.StudentInfoUpsertTopicName)
}
