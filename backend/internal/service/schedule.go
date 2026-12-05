package service

import (
	"context"
	"errors"
	"time"

	"backend/internal/model"
	"backend/internal/repository"
)

var ErrInvalidScheduleFilter = errors.New("week_start must be a Monday and exactly one of group_id or teacher_id must be positive")

type ScheduleService struct {
	repo repository.Schedule
}

func NewScheduleService(repo repository.Schedule) *ScheduleService {
	return &ScheduleService{repo: repo}
}

func (s *ScheduleService) GetSchedule(ctx context.Context, filter model.ScheduleFilter) (model.Schedule, error) {
	if !validWeekStart(filter.WeekStart) || filter.GroupID < 0 || filter.TeacherID < 0 ||
		(filter.GroupID == 0) == (filter.TeacherID == 0) {
		return model.Schedule{}, ErrInvalidScheduleFilter
	}

	semester := semesterForWeek(filter.WeekStart)
	if semester.Start.IsZero() {
		return model.Schedule{WeekStart: filter.WeekStart, Lessons: []model.ScheduleLesson{}}, nil
	}
	return s.repo.GetSchedule(ctx, filter, semester)
}

func validWeekStart(date time.Time) bool {
	return !date.IsZero() && date.Weekday() == time.Monday &&
		date.Hour() == 0 && date.Minute() == 0 && date.Second() == 0 && date.Nanosecond() == 0
}

// Jobs created between terms prepare the upcoming semester.
func semesterForWeek(monday time.Time) model.Semester {
	year := monday.Year()
	date := func(month time.Month, day int) time.Time {
		return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
	}
	terms := []model.Semester{
		{Start: date(time.February, 9), End: date(time.July, 8), GenerationFrom: date(time.December, 31).AddDate(-1, 0, 0)},
		{Start: date(time.September, 1), End: date(time.December, 30), GenerationFrom: date(time.July, 9)},
	}
	for _, term := range terms {
		if !monday.After(term.End) && !monday.AddDate(0, 0, 6).Before(term.Start) {
			return term
		}
	}
	return model.Semester{}
}
