//go:generate go tool mockgen -source=task_handler.go -destination=mocks/mock_task_usecase.go -package=mocks -mock_names=taskUsecase=MockTaskUsecase

package handler

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/ko44d/go-clean-hexapp/internal/usecase/task"
)

type TaskResponse struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// taskUsecase is the input port the handler needs from the usecase layer.
// It is defined here, in the consuming package, following Go convention.
type taskUsecase interface {
	GetTasks(ctx context.Context) ([]task.TaskOutput, error)
	AddTask(ctx context.Context, title string) error
	CompleteTask(ctx context.Context, id string) error
}

type TaskHandler struct {
	usecase taskUsecase
}

func New(usecase taskUsecase) *TaskHandler {
	return &TaskHandler{usecase: usecase}
}

func (h *TaskHandler) GetTasks(c *gin.Context) {
	tasks, err := h.usecase.GetTasks(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get tasks"})
		return
	}
	c.JSON(http.StatusOK, toTaskResponses(tasks))
}

func (h *TaskHandler) AddTask(c *gin.Context) {
	type request struct {
		Title string `json:"title"`
	}
	var req request
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	if err := h.usecase.AddTask(c.Request.Context(), req.Title); err != nil {
		if errors.Is(err, task.ErrInvalidTitle) || errors.Is(err, task.ErrTitleBlank) || errors.Is(err, task.ErrTitleTooLong) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid title"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	c.Status(http.StatusCreated)
}

func (h *TaskHandler) CompleteTask(c *gin.Context) {
	id := c.Query("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing id"})
		return
	}
	if _, err := uuid.Parse(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.usecase.CompleteTask(c.Request.Context(), id); err != nil {
		if errors.Is(err, task.ErrTaskNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	c.Status(http.StatusOK)
}

func toTaskResponses(tasks []task.TaskOutput) []TaskResponse {
	responses := make([]TaskResponse, 0, len(tasks))
	for _, taskOutput := range tasks {
		responses = append(responses, toTaskResponse(taskOutput))
	}
	return responses
}

func toTaskResponse(taskOutput task.TaskOutput) TaskResponse {
	return TaskResponse{
		ID:        taskOutput.ID,
		Title:     taskOutput.Title,
		Status:    taskOutput.Status,
		CreatedAt: taskOutput.CreatedAt,
		UpdatedAt: taskOutput.UpdatedAt,
	}
}
