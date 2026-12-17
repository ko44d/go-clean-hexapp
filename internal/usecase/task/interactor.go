package task

import (
	"context"
	"fmt"

	domain "github.com/ko44d/go-clean-hexapp/internal/domain/task"
)

type Interactor struct {
	repo  domain.Repository
	clock Clock
	idGen IDGenerator
}

func New(repo domain.Repository, clock Clock, idGen IDGenerator) *Interactor {
	return &Interactor{repo: repo, clock: clock, idGen: idGen}
}

func (i *Interactor) GetTasks(ctx context.Context) ([]TaskOutput, error) {
	tasks, err := i.repo.FindAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("GetTasks: %w", err)
	}
	return toTaskOutputs(tasks), nil
}

func (i *Interactor) AddTask(ctx context.Context, title string) error {
	now := i.clock.Now()
	task, err := domain.New(i.idGen.NewID(), title, now, now)
	if err != nil {
		return fmt.Errorf("AddTask: %w", err)
	}
	if err := i.repo.Create(ctx, task); err != nil {
		return fmt.Errorf("AddTask: %w", err)
	}
	return nil
}

func (i *Interactor) CompleteTask(ctx context.Context, id string) error {
	task, err := i.repo.FindByID(ctx, id)
	if err != nil {
		return fmt.Errorf("CompleteTask: %w", err)
	}
	task.Complete(i.clock.Now())
	if err := i.repo.Update(ctx, task); err != nil {
		return fmt.Errorf("CompleteTask: %w", err)
	}
	return nil
}
