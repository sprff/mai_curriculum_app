package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"backend/internal/model"
)

type SchedulePostgres struct {
	db *sql.DB
}

func (r *SchedulePostgres) GetSchedule(ctx context.Context, filter model.ScheduleFilter, semester model.Semester) (model.Schedule, error) {
	schedule := model.Schedule{WeekStart: filter.WeekStart, Lessons: make([]model.ScheduleLesson, 0)}
	rows, err := r.db.QueryContext(ctx, `
		SELECT l.id, $1::date + l.day, l.lesson_number,
		       g.id, COALESCE(g.group_name, ''), t.id, t.name,
		       c.id, COALESCE(c.room_number, ''), s.id, s.name
		FROM public.weekly_lessons AS l
		JOIN public.groups AS g ON g.id = l.group_id
		JOIN public.teachers AS t ON t.id = l.teacher_id
		JOIN public.classrooms AS c ON c.id = l.classroom_id
		JOIN public.subjects AS s ON s.id = l.subject_id
		WHERE l.version_id = (
			SELECT id FROM public.lessons_versions
            WHERE generation_job_id IS NOT NULL
              AND (creation_time AT TIME ZONE 'Europe/Moscow')::date BETWEEN $4::date AND $6::date
            ORDER BY creation_time DESC, id DESC LIMIT 1
        )
        AND $1::date + l.day BETWEEN $5::date AND $6::date
        AND ($2::integer = 0 OR l.group_id = $2)
		AND ($3::integer = 0 OR l.teacher_id = $3)
		ORDER BY l.day, l.lesson_number, g.id, l.id
	`, filter.WeekStart.Format("2006-01-02"), filter.GroupID, filter.TeacherID, semester.GenerationFrom.Format(time.DateOnly), semester.Start.Format(time.DateOnly), semester.End.Format(time.DateOnly))
	if err != nil {
		return model.Schedule{}, fmt.Errorf("error loading schedule: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var lesson model.ScheduleLesson
		if err := rows.Scan(&lesson.ID, &lesson.Date, &lesson.LessonNumber,
			&lesson.GroupID, &lesson.GroupName, &lesson.TeacherID, &lesson.TeacherName,
			&lesson.ClassroomID, &lesson.RoomNumber, &lesson.SubjectID, &lesson.SubjectName); err != nil {
			return model.Schedule{}, fmt.Errorf("error scanning schedule: %w", err)
		}
		schedule.Lessons = append(schedule.Lessons, lesson)
	}
	if err := rows.Err(); err != nil {
		return model.Schedule{}, fmt.Errorf("error reading schedule: %w", err)
	}
	return schedule, nil
}
