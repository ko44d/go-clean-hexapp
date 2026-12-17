package task

import domain "github.com/ko44d/go-clean-hexapp/internal/domain/task"

var (
	ErrTaskNotFound = domain.ErrTaskNotFound
	ErrInvalidTitle = domain.ErrInvalidTitle
	ErrTitleBlank   = domain.ErrTitleBlank
	ErrTitleTooLong = domain.ErrTitleTooLong
)
