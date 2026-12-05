package service

import (
	"context"

	"backend/internal/model"
	"backend/internal/repository"
)

type Generation interface {
	GetGenerationRequest(ctx context.Context) (model.GenerationRequest, error)
	SaveGenerationResult(ctx context.Context, job model.GenerationJob) error
}

type Schedule interface {
	GetSchedule(ctx context.Context, filter model.ScheduleFilter) (model.Schedule, error)
}

type Service struct {
	Generation
	Schedule
	Classroom
	Subject
	Group
}

func NewService(repo *repository.Repository) *Service {
	return &Service{
		Generation: NewGenerationService(repo),
		Schedule:   NewScheduleService(repo),
		Classroom:  NewClassroomService(repo.Classroom),
		Subject:    NewSubjectService(repo.Subject),
		Group:      NewGroupService(repo.Group),
	}
}
