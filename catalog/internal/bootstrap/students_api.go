package bootstrap

import (
	server "github.com/DOBROV1K/ticketflow/catalog/internal/api/student_service_api"
	"github.com/DOBROV1K/ticketflow/catalog/internal/services/studentsService"
)

func InitStudentServiceAPI(studentService *studentsService.StudentService) *server.StudentServiceAPI {
	return server.NewStudentServiceAPI(studentService)
}
