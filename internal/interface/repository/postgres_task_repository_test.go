package repository

import (
	"context"
	"errors"
	"strconv"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	domain "github.com/ko44d/go-clean-hexapp/internal/domain/task"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestPostgresTaskRepository(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Postgres Task Repository Suite")
}

var _ = Describe("postgresTaskRepository", func() {
	Describe("FindByID", func() {
		var (
			ctx       context.Context
			repo      *postgresTaskRepository
			execState *stubExecState
		)

		BeforeEach(func() {
			ctx = context.Background()
			execState = &stubExecState{}
			repo = &postgresTaskRepository{db: &stubQueryExecutor{execState: execState}}
		})

		Context("when no row is found", func() {
			It("returns task not found", func() {
				execState.scanErr = pgx.ErrNoRows

				task, err := repo.FindByID(ctx, "task-1")

				Expect(task).To(BeNil())
				Expect(err).To(MatchError(domain.ErrTaskNotFound))
			})
		})

		Context("when Scan fails", func() {
			It("returns the wrapped scan error", func() {
				expectedErr := errors.New("scan failed")
				execState.scanErr = expectedErr

				task, err := repo.FindByID(ctx, "task-1")

				Expect(task).To(BeNil())
				Expect(err).To(MatchError(MatchRegexp("find task by id")))
				Expect(err).To(MatchError(expectedErr))
			})
		})
	})

	Describe("Update", func() {
		var (
			ctx       context.Context
			repo      *postgresTaskRepository
			testTask  *domain.Task
			execState *stubExecState
		)

		BeforeEach(func() {
			ctx = context.Background()
			execState = &stubExecState{}
			repo = &postgresTaskRepository{db: &stubQueryExecutor{execState: execState}}
			testTask = &domain.Task{
				ID:        "task-1",
				Title:     "Test Task",
				Status:    domain.StatusComplete,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}
		})

		Context("when the task exists", func() {
			It("returns nil", func() {
				execState.rowsAffected = 1

				err := repo.Update(ctx, testTask)

				Expect(err).NotTo(HaveOccurred())
			})
		})

		Context("when the task does not exist", func() {
			It("returns task not found", func() {
				execState.rowsAffected = 0

				err := repo.Update(ctx, testTask)

				Expect(err).To(MatchError(domain.ErrTaskNotFound))
			})
		})

		Context("when ExecContext fails", func() {
			It("returns the execution error", func() {
				expectedErr := errors.New("exec failed")
				execState.execErr = expectedErr

				err := repo.Update(ctx, testTask)

				Expect(err).To(MatchError(MatchRegexp("save task")))
				Expect(err).To(MatchError(expectedErr))
			})
		})
	})
})

type stubExecState struct {
	rowsAffected int64
	execErr      error
	scanErr      error
}

type stubQueryExecutor struct {
	execState *stubExecState
}

func (s *stubQueryExecutor) Exec(_ context.Context, _ string, _ ...any) (pgconn.CommandTag, error) {
	if s.execState.execErr != nil {
		return pgconn.CommandTag{}, s.execState.execErr
	}
	return pgconn.NewCommandTag("UPDATE " + strconv.FormatInt(s.execState.rowsAffected, 10)), nil
}

func (s *stubQueryExecutor) Query(context.Context, string, ...any) (pgx.Rows, error) {
	return nil, errors.New("not implemented")
}

func (s *stubQueryExecutor) QueryRow(context.Context, string, ...any) pgx.Row {
	return stubRow{err: s.execState.scanErr}
}

type stubRow struct {
	err error
}

func (r stubRow) Scan(...any) error {
	if r.err != nil {
		return r.err
	}
	return errors.New("not implemented")
}
