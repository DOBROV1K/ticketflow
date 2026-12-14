package bootstrap

import (
	studentsinfoprocessor "github.com/DOBROV1K/ticketflow/catalog/internal/services/processors/students_info_processor"
	"github.com/DOBROV1K/ticketflow/catalog/internal/services/studentsService"
)

func InitStudentsInfoProcessor(studentService *studentsService.StudentService) *studentsinfoprocessor.StudentsInfoProcessor {
	return studentsinfoprocessor.NewStudentsInfoProcessor(studentService)
}
