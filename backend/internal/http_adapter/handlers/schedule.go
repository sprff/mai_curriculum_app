package handlers

import (
	"context"
	"errors"

	api "backend/internal/http_adapter/router/generated"
	"backend/internal/model"
	"backend/internal/service"
)

func (h *Handler) GetSchedule(ctx context.Context, params api.GetScheduleParams) (api.GetScheduleRes, error) {
	filter := model.ScheduleFilter{WeekStart: params.WeekStart}
	if id, ok := params.GroupID.Get(); ok {
		filter.GroupID = int(id)
	}
	if id, ok := params.TeacherID.Get(); ok {
		filter.TeacherID = int(id)
	}

	schedule, err := h.services.GetSchedule(ctx, filter)
	if err != nil {
		if errors.Is(err, service.ErrInvalidScheduleFilter) {
			return &api.GetScheduleBadRequest{Code: "400", Message: err.Error()}, nil
		}
		return &api.GetScheduleInternalServerError{Code: "500", Message: "error loading schedule"}, nil
	}

	result := &api.WeeklySchedule{
		WeekStart: schedule.WeekStart,
		Lessons:   make([]api.ScheduleLesson, 0, len(schedule.Lessons)),
	}
	for _, lesson := range schedule.Lessons {
		result.Lessons = append(result.Lessons, api.ScheduleLesson{
			ID:           api.EntityId(lesson.ID),
			Date:         lesson.Date,
			LessonNumber: lesson.LessonNumber,
			GroupID:      api.EntityId(lesson.GroupID),
			GroupName:    lesson.GroupName,
			TeacherID:    api.EntityId(lesson.TeacherID),
			TeacherName:  lesson.TeacherName,
			ClassroomID:  api.EntityId(lesson.ClassroomID),
			RoomNumber:   lesson.RoomNumber,
			SubjectID:    api.EntityId(lesson.SubjectID),
			SubjectName:  lesson.SubjectName,
		})
	}
	return result, nil
}
