package model

import "time"

type Semester struct {
	Start          time.Time
	End            time.Time
	GenerationFrom time.Time
}

type ScheduleFilter struct {
	WeekStart time.Time
	GroupID   int
	TeacherID int
}

type Schedule struct {
	WeekStart time.Time
	Lessons   []ScheduleLesson
}

type ScheduleLesson struct {
	ID           int
	Date         time.Time
	LessonNumber int
	GroupID      int
	GroupName    string
	TeacherID    int
	TeacherName  string
	ClassroomID  int
	RoomNumber   string
	SubjectID    int
	SubjectName  string
}
