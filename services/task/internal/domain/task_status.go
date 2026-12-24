// Package domain contains domain models for the application.
package domain

import (
	"encoding/json/v2"
	"fmt"
)

// TaskStatus represents the status of a task.
type TaskStatus string

const (
	// TaskStatusTodo represents a task that is yet to be started.
	TaskStatusTodo TaskStatus = "todo"
	// TaskStatusInProgress represents a task that is currently in progress.
	TaskStatusInProgress TaskStatus = "in_progress"
	// TaskStatusDone represents a task that has been completed.
	TaskStatusDone TaskStatus = "done"
)

// IsValid returns true if the status is valid, false otherwise.
func (status TaskStatus) IsValid() bool {
	switch status {
	case TaskStatusTodo, TaskStatusInProgress, TaskStatusDone:
		return true
	default:
		return false
	}
}

// UnmarshalJSON unmarshals a JSON string into a TaskStatus.
func (status *TaskStatus) UnmarshalJSON(data []byte) error {
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	statusTask := TaskStatus(raw)
	if !statusTask.IsValid() {
		return fmt.Errorf("invalid task status: %s", raw)
	}
	*status = statusTask
	return nil
}
