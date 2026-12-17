package task_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	domainmocks "github.com/ko44d/go-clean-hexapp/internal/domain/task/mocks"
	"github.com/ko44d/go-clean-hexapp/internal/usecase/task/mocks"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"go.uber.org/mock/gomock"

	domain "github.com/ko44d/go-clean-hexapp/internal/domain/task"
	"github.com/ko44d/go-clean-hexapp/internal/usecase/task"
)

func TestTaskInteractor(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Task Interactor Suite")
}

var _ = Describe("Task Interactor", func() {
	var (
		ctrl       *gomock.Controller
		mockRepo   *domainmocks.MockRepository
		mockClock  *mocks.MockClock
		mockIDGen  *mocks.MockIDGenerator
		interactor *task.Interactor
		ctx        context.Context

		createdAt = time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
		fixedNow  = time.Date(2026, 1, 3, 4, 5, 6, 0, time.UTC)
		fixedID   = "00000000-0000-4000-8000-000000000001"
	)

	BeforeEach(func() {
		ctrl = gomock.NewController(GinkgoT())
		mockRepo = domainmocks.NewMockRepository(ctrl)
		mockClock = mocks.NewMockClock(ctrl)
		mockIDGen = mocks.NewMockIDGenerator(ctrl)
		interactor = task.New(mockRepo, mockClock, mockIDGen)
		ctx = context.Background()
	})

	AfterEach(func() {
		ctrl.Finish()
	})

	Describe("GetTasks", func() {
		Context("when repository returns tasks successfully", func() {
			It("should return all tasks", func() {
				repositoryTasks := []*domain.Task{
					{
						ID:        "task-1",
						Title:     "Test Task 1",
						Status:    domain.StatusTodo,
						CreatedAt: createdAt,
						UpdatedAt: createdAt,
					},
					{
						ID:        "task-2",
						Title:     "Test Task 2",
						Status:    domain.StatusComplete,
						CreatedAt: createdAt,
						UpdatedAt: createdAt,
					},
				}

				mockRepo.EXPECT().FindAll(ctx).Return(repositoryTasks, nil)

				tasks, err := interactor.GetTasks(ctx)

				Expect(err).To(BeNil())
				Expect(tasks).To(HaveLen(2))
				Expect(tasks[0].ID).To(Equal("task-1"))
				Expect(tasks[0].Title).To(Equal("Test Task 1"))
				Expect(tasks[0].Status).To(Equal("todo"))
				Expect(tasks[0].CreatedAt).To(Equal(createdAt))
				Expect(tasks[0].UpdatedAt).To(Equal(createdAt))
				Expect(tasks[1].ID).To(Equal("task-2"))
				Expect(tasks[1].Title).To(Equal("Test Task 2"))
				Expect(tasks[1].Status).To(Equal("complete"))
			})
		})

		Context("when repository returns an error", func() {
			It("should return the error", func() {
				expectedError := errors.New("database error")
				mockRepo.EXPECT().FindAll(ctx).Return(nil, expectedError)

				tasks, err := interactor.GetTasks(ctx)

				Expect(err).To(MatchError(expectedError))
				Expect(tasks).To(BeNil())
			})
		})

		Context("when repository returns empty list", func() {
			It("should return empty list", func() {
				mockRepo.EXPECT().FindAll(ctx).Return([]*domain.Task{}, nil)

				tasks, err := interactor.GetTasks(ctx)

				Expect(err).To(BeNil())
				Expect(tasks).To(BeEmpty())
			})
		})
	})

	Describe("AddTask", func() {
		Context("when title is valid", func() {
			It("should create a new task successfully", func() {
				title := "New Task"
				mockClock.EXPECT().Now().Return(fixedNow)
				mockIDGen.EXPECT().NewID().Return(fixedID)
				mockRepo.EXPECT().Create(ctx, &domain.Task{
					ID:        fixedID,
					Title:     title,
					Status:    domain.StatusTodo,
					CreatedAt: fixedNow,
					UpdatedAt: fixedNow,
				}).Return(nil)

				err := interactor.AddTask(ctx, title)

				Expect(err).To(BeNil())
			})
		})

		Context("when title is empty", func() {
			It("should return validation error", func() {
				mockClock.EXPECT().Now().Return(fixedNow)
				mockIDGen.EXPECT().NewID().Return(fixedID)

				err := interactor.AddTask(ctx, "")

				Expect(err).To(MatchError(domain.ErrInvalidTitle))
			})
		})

		Context("when title contains only whitespace", func() {
			It("should return blank title error", func() {
				mockClock.EXPECT().Now().Return(fixedNow)
				mockIDGen.EXPECT().NewID().Return(fixedID)

				err := interactor.AddTask(ctx, "   ")

				Expect(err).To(MatchError(domain.ErrTitleBlank))
			})
		})

		Context("when title exceeds 200 characters", func() {
			It("should return title too long error", func() {
				mockClock.EXPECT().Now().Return(fixedNow)
				mockIDGen.EXPECT().NewID().Return(fixedID)

				err := interactor.AddTask(ctx, strings.Repeat("a", 201))

				Expect(err).To(MatchError(domain.ErrTitleTooLong))
			})
		})

		Context("when repository returns an error", func() {
			It("should return the error", func() {
				title := "New Task"
				expectedError := errors.New("database error")
				mockClock.EXPECT().Now().Return(fixedNow)
				mockIDGen.EXPECT().NewID().Return(fixedID)
				mockRepo.EXPECT().Create(ctx, gomock.Any()).Return(expectedError)

				err := interactor.AddTask(ctx, title)

				Expect(err).To(MatchError(expectedError))
			})
		})
	})

	Describe("CompleteTask", func() {
		Context("when task exists", func() {
			It("should mark task as complete and update it", func() {
				taskID := "task-1"
				existingTask := &domain.Task{
					ID:        taskID,
					Title:     "Test Task",
					Status:    domain.StatusTodo,
					CreatedAt: createdAt,
					UpdatedAt: createdAt,
				}

				mockRepo.EXPECT().FindByID(ctx, taskID).Return(existingTask, nil)
				mockClock.EXPECT().Now().Return(fixedNow)
				mockRepo.EXPECT().Update(ctx, &domain.Task{
					ID:        taskID,
					Title:     "Test Task",
					Status:    domain.StatusComplete,
					CreatedAt: createdAt,
					UpdatedAt: fixedNow,
				}).Return(nil)

				err := interactor.CompleteTask(ctx, taskID)

				Expect(err).To(BeNil())
			})
		})

		Context("when task does not exist", func() {
			It("should return task not found error", func() {
				taskID := "non-existent-id"
				mockRepo.EXPECT().FindByID(ctx, taskID).Return(nil, domain.ErrTaskNotFound)

				err := interactor.CompleteTask(ctx, taskID)

				Expect(err).To(MatchError(domain.ErrTaskNotFound))
			})
		})

		Context("when FindByID returns an error", func() {
			It("should return the error", func() {
				taskID := "task-1"
				expectedError := errors.New("database error")
				mockRepo.EXPECT().FindByID(ctx, taskID).Return(nil, expectedError)

				err := interactor.CompleteTask(ctx, taskID)

				Expect(err).To(MatchError(expectedError))
			})
		})

		Context("when Update returns an error", func() {
			It("should return the error", func() {
				taskID := "task-1"
				existingTask := &domain.Task{
					ID:        taskID,
					Title:     "Test Task",
					Status:    domain.StatusTodo,
					CreatedAt: createdAt,
					UpdatedAt: createdAt,
				}
				expectedError := errors.New("update failed")

				mockRepo.EXPECT().FindByID(ctx, taskID).Return(existingTask, nil)
				mockClock.EXPECT().Now().Return(fixedNow)
				mockRepo.EXPECT().Update(ctx, gomock.Any()).Return(expectedError)

				err := interactor.CompleteTask(ctx, taskID)

				Expect(err).To(MatchError(expectedError))
			})
		})
	})
})
