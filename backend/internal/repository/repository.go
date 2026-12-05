package repository

import (
	"context"
	"database/sql"

	"backend/internal/model"
)

type GenerationPostgres struct {
	db *sql.DB
}

type Generation interface {
	GetGenerationRequest(context.Context) (model.GenerationRequest, error)
	SaveGenerationResult(context.Context, model.GenerationJob) error
}

type Schedule interface {
	GetSchedule(context.Context, model.ScheduleFilter, model.Semester) (model.Schedule, error)
}

type Repository struct {
	Generation
	Schedule
	Classroom
	Subject
	Group
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{
		Generation: &GenerationPostgres{db: db},
		Schedule:   &SchedulePostgres{db: db},
		Classroom:  &ClassroomPostgres{db: db},
		Subject:    &SubjectPostgres{db: db},
		Group:      &GroupPostgres{db: db},
	}
}
