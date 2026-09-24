package memory

import (
	"context"
	"fmt"
	"sync"

	"github.com/fmulet/devboard/internal/domain"
)

// TaskRepository is an in-memory implementation of the TaskRepository interface.
type TaskRepository struct {
	mu    sync.RWMutex
	tasks map[string]*domain.Task
}

// NewTaskRepository creates a new TaskRepository.
func NewTaskRepository() *TaskRepository {
	return &TaskRepository{
		tasks: make(map[string]*domain.Task),
	}
}

// CreateTask creates a new task in the repository.
func (r *TaskRepository) CreateTask(_ context.Context, task *domain.Task) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	task.ID = fmt.Sprintf("task_%d", len(r.tasks)+1)
	r.tasks[task.ID] = task
	return nil
}

// UpdateTask updates an existing task in the repository.
func (r *TaskRepository) UpdateTask(_ context.Context, task *domain.Task) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.tasks[task.ID] = task
	return nil
}

// GetByID returns a task by its ID.
func (r *TaskRepository) GetByID(_ context.Context, id string) (*domain.Task, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	task, ok := r.tasks[id]
	if !ok {
		// 🔴 Antes: return nil, fmt.Errorf("task not found")
		// 🟢 Ahora: Envolvemos domain.ErrNotFound usando %w
		return nil, fmt.Errorf("task not found: %w", domain.ErrNotFound)
	}
	return task, nil
}

// ListByProjectID returns all tasks for a given project ID.
func (r *TaskRepository) ListByProjectID(_ context.Context, projectID string) ([]*domain.Task, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var result []*domain.Task

	for _, task := range r.tasks {
		if task.ProjectID == projectID {
			result = append(result, task)
		}
	}
	return result, nil
}
