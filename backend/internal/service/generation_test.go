package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"backend/internal/model"
)

type generationRecorder struct {
	GenerationStore
	saved bool
}

func (r *generationRecorder) SaveGenerationResult(context.Context, model.GenerationJob) error {
	r.saved = true
	return nil
}

func TestGenerationLessonFields(t *testing.T) {
	for _, tc := range []struct {
		lesson model.GenerationLesson
		valid  bool
	}{
		{model.GenerationLesson{Day: 0, LessonNumber: 1, GroupID: 1, TeacherID: 1, ClassroomID: 1, SubjectID: 1}, true},
		{model.GenerationLesson{Day: 6, LessonNumber: 7, GroupID: 1, TeacherID: 1, ClassroomID: 1, SubjectID: 1}, true},
		{model.GenerationLesson{Day: -1, LessonNumber: 1, GroupID: 1, TeacherID: 1, ClassroomID: 1, SubjectID: 1}, false},
		{model.GenerationLesson{Day: 7, LessonNumber: 1, GroupID: 1, TeacherID: 1, ClassroomID: 1, SubjectID: 1}, false},
		{model.GenerationLesson{Day: 0, LessonNumber: 0, GroupID: 1, TeacherID: 1, ClassroomID: 1, SubjectID: 1}, false},
		{model.GenerationLesson{Day: 0, LessonNumber: 8, GroupID: 1, TeacherID: 1, ClassroomID: 1, SubjectID: 1}, false},
		{model.GenerationLesson{Day: 0, LessonNumber: 1, GroupID: 0, TeacherID: 1, ClassroomID: 1, SubjectID: 1}, false},
		{model.GenerationLesson{Day: 0, LessonNumber: 1, GroupID: 1, TeacherID: -1, ClassroomID: 1, SubjectID: 1}, false},
		{model.GenerationLesson{Day: 0, LessonNumber: 1, GroupID: 1, TeacherID: 1, ClassroomID: 0, SubjectID: 1}, false},
		{model.GenerationLesson{Day: 0, LessonNumber: 1, GroupID: 1, TeacherID: 1, ClassroomID: 1, SubjectID: -1}, false},
	} {
		now := time.Now()
		job := model.GenerationJob{
			ID: "test", Status: model.GenerationJobDone, CreatedAt: now,
			FinishedAt: &now, Result: []model.GenerationLesson{tc.lesson},
		}
		repo := &generationRecorder{}
		err := NewGenerationService(repo).SaveGenerationResult(t.Context(), job)
		if repo.saved != tc.valid || (tc.valid && err != nil) || (!tc.valid && !errors.Is(err, ErrInvalidGenerationResult)) {
			t.Errorf("lesson %+v: saved = %t, err = %v", tc.lesson, repo.saved, err)
		}
	}
}
