package domain

import (
	"encoding/json/v2"
	"testing"
)

type CreateTaskRequest struct {
	Title  string     `json:"title"`
	Status TaskStatus `json:"status"`
}

func TestCreateTaskRequestWithValidStatus(t *testing.T) {
	body := []byte(`{"title": "Test Task", "status": "todo"}`)

	var req CreateTaskRequest

	err := json.Unmarshal(body, &req)
	if err != nil {
		t.Fatalf("Failed to unmarshal: %v", err)
	}

	if req.Status != TaskStatusTodo {
		t.Errorf("Expected status to be 'todo', got '%s'", req.Status)
	}

}

func TestCreateTaskRequestWithInvalidStatus(t *testing.T) {
	body := []byte(`{"title": "Test Task", "status": "invalid"}`)

	var req CreateTaskRequest

	err := json.Unmarshal(body, &req)
	if err == nil {
		t.Fatalf("Failed to unmarshal: %v", err)
	}

	expected := `Task status must be one of: todo, in-progress, done`
	if err.Error() != expected {
		t.Fatalf("Expected error message '%s', got '%s'", expected, err.Error())
	}
}
