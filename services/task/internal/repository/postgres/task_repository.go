package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/fmulet/devboard/services/task/internal/domain"
	generated "github.com/fmulet/devboard/services/task/internal/repository/postgres/generated"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

// TaskRepository is a repository for tasks
type TaskRepository struct {
	pool    *pgxpool.Pool
	queries *generated.Queries
}

// NewTaskRepository creates a new TaskRepository
func NewTaskRepository(pool *pgxpool.Pool) *TaskRepository {
	return &TaskRepository{
		pool:    pool,
		queries: generated.New(pool),
	}
}

// Create creates a new task
func (r *TaskRepository) Create(ctx context.Context, task *domain.Task) error {
	var projectID pgtype.UUID
	if err := projectID.Scan(task.ProjectID); err != nil {
		return fmt.Errorf("invalid project ID: %w", domain.ErrInvalidInput)
	}

	var createdBy pgtype.UUID
	if err := createdBy.Scan(task.CreatedBy); err != nil {
		return fmt.Errorf("invalid created by: %w", domain.ErrInvalidInput)
	}

	result, err := r.queries.CreateTask(ctx, generated.CreateTaskParams{
		ProjectID:   projectID,
		Title:       task.Title,
		Description: task.Description,
		Status:      string(task.Status),
		CreatedBy:   createdBy,
	})
	if err != nil {
		return fmt.Errorf("failed to create task: %w", err)
	}
	task.ID = result.ID.String()
	task.CreatedAt = result.CreatedAt.Time
	task.UpdatedAt = result.UpdatedAt.Time
	return nil
}

// Update updates an existing task in the database
func (r *TaskRepository) Update(ctx context.Context, task *domain.Task) error {
	var id pgtype.UUID
	if err := id.Scan(task.ID); err != nil {
		return fmt.Errorf("invalid task ID: %w", domain.ErrInvalidInput)
	}

	var assigneeID pgtype.UUID
	if task.AssigneeID != nil {
		if err := assigneeID.Scan(*task.AssigneeID); err != nil {
			return fmt.Errorf("invalid assignee ID: %w", domain.ErrInvalidInput)
		}
	}
	_, err := r.queries.UpdateTask(ctx, generated.UpdateTaskParams{
		ID:          id,
		Title:       task.Title,
		Description: task.Description,
		Status:      string(task.Status),
		AssigneeID:  assigneeID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("task not found: %w", domain.ErrNotFound)
		}
		return fmt.Errorf("failed to update task: %w", err)
	}
	return nil
}

// GetByID returns a task by its ID
func (r *TaskRepository) GetByID(ctx context.Context, id string) (*domain.Task, error) {
	var pgID pgtype.UUID
	if err := pgID.Scan(id); err != nil {
		return nil, fmt.Errorf("invalid task ID: %w", domain.ErrInvalidInput)
	}
	task, err := r.queries.GetTask(ctx, pgID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("task not found: %w", domain.ErrNotFound)
		}
		return nil, fmt.Errorf("failed to get task: %w", err)
	}
	return toDomainTask(task), nil
}

// ListByProjectID returns all tasks for a given project ID
func (r *TaskRepository) ListByProjectID(ctx context.Context, id string) ([]*domain.Task, error) {
	var pgProjectID pgtype.UUID
	if err := pgProjectID.Scan(id); err != nil {
		return nil, fmt.Errorf("invalid project ID: %w", domain.ErrInvalidInput)
	}
	results, err := r.queries.ListTasksByProject(ctx, pgProjectID)
	if err != nil {
		return nil, fmt.Errorf("failed to list tasks: %w", err)
	}

	tasks := make([]*domain.Task, len(results))
	for i, t := range results {
		tasks[i] = toDomainTask(t)
	}
	return tasks, nil
}

func toDomainTask(t generated.Task) *domain.Task {
	task := &domain.Task{
		ID:          t.ID.String(),
		ProjectID:   t.ProjectID.String(),
		Title:       t.Title,
		Description: t.Description,
		Status:      domain.TaskStatus(t.Status),
		CreatedBy:   t.CreatedBy.String(),
		CreatedAt:   t.CreatedAt.Time,
		UpdatedAt:   t.UpdatedAt.Time,
	}

	if t.AssigneeID.Valid {
		id := t.AssigneeID.String()
		task.AssigneeID = &id
	}
	return task
}
