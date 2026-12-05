package service

import (
	"context"
	"errors"
	"fmt"

	"backend/internal/model"
	"backend/internal/repository"
)

var ErrInvalidGenerationResult = errors.New("invalid generation result")

type GenerationService struct {
	repo repository.Generation
}

func NewGenerationService(repo repository.Generation) *GenerationService {
	return &GenerationService{repo: repo}
}

func (s *GenerationService) GetGenerationRequest(ctx context.Context) (model.GenerationRequest, error) {
	return s.repo.GetGenerationRequest(ctx)
}

func (s *GenerationService) SaveGenerationResult(ctx context.Context, job model.GenerationJob) error {
	if job.Status != model.GenerationJobDone {
		return nil
	}
	if job.ID == "" || job.CreatedAt.IsZero() || job.FinishedAt == nil ||
		job.Error != nil || job.CancelRequested || job.Result == nil {
		return ErrInvalidGenerationResult
	}

	groups := make(map[[3]int]bool)
	teachers := make(map[[3]int]bool)
	classrooms := make(map[[3]int]bool)
	for _, lesson := range job.Result {
		if lesson.Day < 0 || lesson.Day > 6 || lesson.LessonNumber < 1 || lesson.LessonNumber > 7 ||
			lesson.GroupID <= 0 || lesson.TeacherID <= 0 || lesson.ClassroomID <= 0 || lesson.SubjectID <= 0 {
			return ErrInvalidGenerationResult
		}
		group := [3]int{lesson.Day, lesson.LessonNumber, lesson.GroupID}
		teacher := [3]int{lesson.Day, lesson.LessonNumber, lesson.TeacherID}
		classroom := [3]int{lesson.Day, lesson.LessonNumber, lesson.ClassroomID}
		if groups[group] || teachers[teacher] || classrooms[classroom] {
			return fmt.Errorf("%w: overlapping lessons", ErrInvalidGenerationResult)
		}
		groups[group], teachers[teacher], classrooms[classroom] = true, true, true
	}

	return s.repo.SaveGenerationResult(ctx, job)
}
