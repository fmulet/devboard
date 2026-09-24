package domain

import (
	"errors"
	"time"
)

// Task represents a task in the system.
type Task struct {
	ID          string
	ProjectID   string
	Title       string
	Description string
	Status      TaskStatus
	AssigneeID  *string //es opcional, por eso puntero
	CreatedBy   string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// NewTask creates a new Task with the given parameters.
func NewTask(projectID, title, createdBy string) *Task {
	now := time.Now()

	return &Task{
		ProjectID: projectID,
		Title:     title,
		Status:    TaskStatusTodo,
		CreatedBy: createdBy,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

var (
	// ErrTaskAlreadyDone is returned when a task is already done.
	ErrTaskAlreadyDone = errors.New("task already done")
	// ErrTaskNotAssignable is returned when a task is not assignable.
	ErrTaskNotAssignable = errors.New("task not assignable")
	// ErrInvalidStatus is returned when an invalid status is provided.
	ErrInvalidStatus = errors.New("invalid status")
)

// AssignTo assigns a task to a user.
func (task *Task) AssignTo(userID string) error {
	if task.Status == TaskStatusDone {
		return ErrTaskAlreadyDone
	}
	task.AssigneeID = &userID
	task.UpdatedAt = time.Now()
	return nil
}

// MarkAsDone marks a task as done.
func (task *Task) MarkAsDone() error {
	if task.Status == TaskStatusDone {
		return ErrTaskAlreadyDone
	}
	task.Status = TaskStatusDone
	task.UpdatedAt = time.Now()
	return nil
}

// MoveToStatus moves a task to a different status.
func (task *Task) MoveToStatus(status TaskStatus) error {
	if !status.IsValid() {
		return ErrInvalidStatus
	}
	task.Status = status
	task.UpdatedAt = time.Now()
	return nil
}
