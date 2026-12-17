package task

import (
	"strings"
	"time"
	"unicode/utf8"
)

const maxTitleLength = 200

type Status string

const (
	StatusTodo     Status = "todo"
	StatusComplete Status = "complete"
)

type Task struct {
	ID        string
	Title     string
	Status    Status
	CreatedAt time.Time
	UpdatedAt time.Time
}

func New(id string, title string, createdAt time.Time, updatedAt time.Time) (*Task, error) {
	if title == "" {
		return nil, ErrInvalidTitle
	}
	if strings.TrimSpace(title) == "" {
		return nil, ErrTitleBlank
	}
	if utf8.RuneCountInString(title) > maxTitleLength {
		return nil, ErrTitleTooLong
	}

	return &Task{
		ID:        id,
		Title:     title,
		Status:    StatusTodo,
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}, nil
}

func (t *Task) Complete(now time.Time) {
	t.Status = StatusComplete
	t.UpdatedAt = now
}
