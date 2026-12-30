package usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/fmulet/devboard/services/task/internal/domain"
)

// TaskCommandRepository defines the interface for task command operations.
type TaskCommandRepository interface {
	Create(ctx context.Context, task *domain.Task) error
	Update(ctx context.Context, task *domain.Task) error
}

// TaskQueryRepository defines the interface for task query operations.
type TaskQueryRepository interface {
	GetByID(ctx context.Context, taskID string) (*domain.Task, error)
	ListByProjectID(ctx context.Context, projectID string) ([]*domain.Task, error)
}

// TaskUseCase defines the use case for task operations.
type TaskUseCase struct {
	commands      TaskCommandRepository
	queries       TaskQueryRepository
	projectAccess ProjectAccessChecker
}

// NewTaskUseCase creates a new TaskUseCase with the given command and query repositories.
func NewTaskUseCase(commands TaskCommandRepository, queries TaskQueryRepository, projectAccess ProjectAccessChecker) *TaskUseCase {
	return &TaskUseCase{
		commands:      commands,
		queries:       queries,
		projectAccess: projectAccess,
	}
}

// Create creates a new task using the command repository.
func (uc *TaskUseCase) Create(ctx context.Context, projectID, title, createBy string) (*domain.Task, error) {
	_, err := uc.projectAccess.ValidateProjectAccess(ctx, projectID, createBy)
	if err != nil {
		return nil, err
	}
	task := domain.NewTask(projectID, title, createBy)
	if err := uc.commands.Create(ctx, task); err != nil {
		return nil, fmt.Errorf("task creating: %w", err)
	}
	return task, nil
}

// UpdateTaskStatus updates the status of a task using the command repository.
func (uc *TaskUseCase) UpdateTaskStatus(ctx context.Context, taskID string, status domain.TaskStatus, requesterID string) (*domain.Task, error) {
	task, err := uc.GetTask(ctx, taskID, requesterID)
	if err != nil {
		return nil, fmt.Errorf("task not found: %w", err)
	}
	if err := task.MoveToStatus(status); err != nil {
		return nil, fmt.Errorf("task updating: %w", err)
	}
	if err := uc.commands.Update(ctx, task); err != nil {
		return nil, fmt.Errorf("task updating: %w", err)
	}
	return task, nil
}

// ListByProjectID lists all tasks for a given project ID using the query repository.
func (uc *TaskUseCase) ListByProjectID(ctx context.Context, projectID string, requesterID string) ([]*domain.Task, error) {
	if requesterID == "" {
		return nil, domain.ErrUnauthorized
	}

	_, err := uc.projectAccess.ValidateProjectAccess(ctx, projectID, requesterID)
	if err != nil {
		return nil, err
	}
	tasks, err := uc.queries.ListByProjectID(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("task listing: %w", err)
	}
	return tasks, nil
}

// Assign assigns a task to a user using the command repository.
func (uc *TaskUseCase) Assign(ctx context.Context, taskID, userID string, requesterID string) (*domain.Task, error) {
	task, err := uc.GetTask(ctx, taskID, requesterID)
	if err != nil {
		return nil, fmt.Errorf("task not found: %w", err)
	}
	if userID == "" {
		return nil, domain.ErrInvalidInput
	}
	_, err = uc.projectAccess.ValidateProjectAccess(ctx, task.ProjectID, userID)
	if err != nil {
		if errors.Is(err, domain.ErrForbidden) {
			return nil, fmt.Errorf("el usuario asignado debe pertenecer al workspace del proyecto: %w", domain.ErrInvalidInput)
		}
		return nil, fmt.Errorf("validando destinatario de la tarea %s: %w", taskID, err)
	}
	if err := task.AssignTo(userID); err != nil {
		return nil, fmt.Errorf("task assigning: %w", err)
	}
	if err := uc.commands.Update(ctx, task); err != nil {
		return nil, fmt.Errorf("task assigning: %w", err)
	}
	return task, nil
}

// GetTask retrieves a task by its ID using the query repository.
func (uc *TaskUseCase) GetTask(ctx context.Context, taskID string, requesterID string) (*domain.Task, error) {
	task, err := uc.queries.GetByID(ctx, taskID)
	if err != nil {
		return nil, fmt.Errorf("task not found: %w", err)
	}
	if requesterID == "" {
		return nil, domain.ErrUnauthorized
	}
	_, err = uc.projectAccess.ValidateProjectAccess(ctx, task.ProjectID, requesterID)
	if err != nil {
		return nil, fmt.Errorf("Validando acceso a la tarea %s: %w", taskID, err)
	}

	return task, nil
}
