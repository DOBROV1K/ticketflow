package studentsinfoprocessor

import (
	"context"

	"github.com/DOBROV1K/ticketflow/catalog/internal/models"
)

func (p *StudentsInfoProcessor) Handle(ctx context.Context, studentsInfo *models.StudentInfo) error {
	return p.studentService.UpsertStudentInfo(ctx, []*models.StudentInfo{studentsInfo})
}
