package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"backend/internal/model"
)

func TestScheduleFilterIDs(t *testing.T) {
	// During the summer break a valid filter returns an empty schedule.
	week := time.Date(2026, time.August, 3, 0, 0, 0, 0, time.UTC)
	s := NewScheduleService(nil)
	for _, tc := range []struct {
		group, teacher int
		valid          bool
	}{
		{0, 0, false}, {1, 0, true}, {0, 1, true}, {1, 1, false},
		{-1, 0, false}, {0, -1, false}, {-1, 1, false}, {1, -1, false}, {-1, -1, false},
	} {
		filter := model.ScheduleFilter{WeekStart: week, GroupID: tc.group, TeacherID: tc.teacher}
		result, err := s.GetSchedule(context.Background(), filter)
		if tc.valid {
			if err != nil || result.WeekStart != week || result.Lessons == nil || len(result.Lessons) != 0 {
				t.Errorf("IDs (%d, %d): schedule = %+v, err = %v", tc.group, tc.teacher, result, err)
			}
		} else if !errors.Is(err, ErrInvalidScheduleFilter) {
			t.Errorf("IDs (%d, %d): expected invalid filter, got %v", tc.group, tc.teacher, err)
		}
	}
}

func TestSemesterForWeekBoundaries(t *testing.T) {
	for _, tc := range []struct {
		monday, semesterStart string
	}{
		{"2025-08-25", ""}, {"2025-09-01", "2025-09-01"},
		{"2026-02-02", ""}, {"2026-02-09", "2026-02-09"},
		{"2026-07-06", "2026-02-09"}, {"2026-07-13", ""},
		{"2026-08-31", "2026-09-01"}, {"2026-12-28", "2026-09-01"},
		{"2027-02-08", "2027-02-09"},
		{"2025-02-03", "2025-02-09"}, {"2024-07-08", "2024-02-09"},
	} {
		monday, err := time.Parse(time.DateOnly, tc.monday)
		if err != nil {
			t.Fatal(err)
		}
		start := semesterForWeek(monday).Start
		if tc.semesterStart == "" && start.IsZero() {
			continue
		}
		if got := start.Format(time.DateOnly); got != tc.semesterStart {
			t.Errorf("week %s: semester starts %s, want %s", tc.monday, got, tc.semesterStart)
		}
	}
}

type scheduleReaderStub struct {
	filter   model.ScheduleFilter
	semester model.Semester
	result   model.Schedule
	err      error
}

func (r *scheduleReaderStub) GetSchedule(_ context.Context, filter model.ScheduleFilter, semester model.Semester) (model.Schedule, error) {
	r.filter, r.semester = filter, semester
	return r.result, r.err
}

func TestScheduleReaderContract(t *testing.T) {
	week := time.Date(2026, time.September, 7, 0, 0, 0, 0, time.UTC)
	filter := model.ScheduleFilter{WeekStart: week, GroupID: 42}
	reader := &scheduleReaderStub{result: model.Schedule{WeekStart: week, Lessons: []model.ScheduleLesson{{ID: 17}}}}
	s := NewService(nil, reader)
	result, err := s.GetSchedule(t.Context(), filter)
	if err != nil || result.WeekStart != week || len(result.Lessons) != 1 || result.Lessons[0].ID != 17 {
		t.Fatalf("unexpected schedule: %+v, err: %v", result, err)
	}
	start := time.Date(2026, time.September, 1, 0, 0, 0, 0, time.UTC)
	if reader.filter != filter || !reader.semester.Start.Equal(start) {
		t.Fatalf("unexpected repository arguments: %+v, %+v", reader.filter, reader.semester)
	}
	reader.err = errors.New("read failed")
	if _, err := s.GetSchedule(t.Context(), filter); !errors.Is(err, reader.err) {
		t.Fatalf("expected storage error, got %v", err)
	}
}
