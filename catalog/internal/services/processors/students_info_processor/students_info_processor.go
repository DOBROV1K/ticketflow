package studentsinfoprocessor

import (
	"context"

	"github.com/DOBROV1K/ticketflow/catalog/internal/models"
)

type studentService interface {
	UpsertStudentInfo(ctx context.Context, studentsInfos []*models.StudentInfo) error
}

type StudentsInfoProcessor struct {
	studentService studentService
}

func NewStudentsInfoProcessor(studentService studentService) *StudentsInfoProcessor {
	return &StudentsInfoProcessor{
		studentService: studentService,
	}
}
