package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/fmulet/devboard/services/task/internal/domain"
	"github.com/fmulet/devboard/services/task/internal/middlewares"
	"github.com/fmulet/devboard/services/task/internal/usecase"
	"github.com/fmulet/devboard/services/task/internal/validator"
)

// TaskHandler handles task-related HTTP requests.
type TaskHandler struct {
	usercase  *usecase.TaskUseCase
	validator *validator.Validator
	logger    *slog.Logger
}

type updateStatusRequest struct {
	Status domain.TaskStatus `json:"status" validate:"required"`
}

type assignTaskRequest struct {
	AssigneeID string `json:"assignee_id" validate:"required,uuid4"`
}

// NewTaskHandler creates a new TaskHandler.
func NewTaskHandler(usercase *usecase.TaskUseCase, validator *validator.Validator, logger *slog.Logger) *TaskHandler {
	return &TaskHandler{
		usercase:  usercase,
		validator: validator,
		logger:    logger,
	}
}

type createTaskRequest struct {
	ProjectID string `json:"project_id" validate:"required"`
	Title     string `json:"title" validate:"required,min=3,max=200"`
}

type createTaskResponse struct {
	ID        string `json:"id"`
	ProjectID string `json:"project_id"`
	Title     string `json:"title"`
}

type taskResponse struct {
	ID          string            `json:"id"`
	ProjectID   string            `json:"project_id"`
	Title       string            `json:"title"`
	Description string            `json:"description,omitempty"`
	Status      domain.TaskStatus `json:"status"`
	AssigneeID  *string           `json:"assignee_id,omitempty"`
	CreatedBy   string            `json:"created_by"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

func toTaskResponse(task *domain.Task) taskResponse {
	return taskResponse{
		ID:          task.ID,
		ProjectID:   task.ProjectID,
		Title:       task.Title,
		Description: task.Description,
		Status:      task.Status,
		AssigneeID:  task.AssigneeID,
		CreatedBy:   task.CreatedBy,
		CreatedAt:   task.CreatedAt,
		UpdatedAt:   task.UpdatedAt,
	}
}

// Create handles the creation of a new task.
//
// @Summary Create a new task
// @Description Create a new task
// @Tags tasks
// @Accept json
// @Produce json
// @Param task body createTaskRequest true "Task data"
// @Success 201 {object} createTaskResponse
// @Failure 400 {object} errorResponse
// @Router /tasks [post]
// @Security BearerAuth
func (h *TaskHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		RespondError(w, r, h.logger, domain.ErrInvalidInput)
		return
	}
	if err := h.validator.Validate(req); err != nil {
		if err := RespondValidationError(w, err); err != nil {
			h.logger.ErrorContext(
				r.Context(),
				"write validate response error",
				"error", err,
				"method", r.Method,
				"path", r.URL.Path,
			)
		}
		return
	}

	userID := middlewares.GetUserID(r)
	if userID == "" {
		RespondError(w, r, h.logger, domain.ErrUnauthorized)
		return
	}

	task, err := h.usercase.Create(r.Context(), req.ProjectID, req.Title, userID)
	if err != nil {
		RespondError(w, r, h.logger, err)
		return
	}
	if err := ResponseJSON(w, http.StatusCreated, createTaskResponse{
		ID:        task.ID,
		ProjectID: task.ProjectID,
		Title:     task.Title,
	}); err != nil {
		h.logger.ErrorContext(
			r.Context(),
			"write task response error",
			"error", err,
			"method", r.Method,
			"path", r.URL.Path,
		)
		return
	}
}

// GetTask returns a task by its ID
//
// @Summary Get task by ID
// @Description Returns a task by its ID
// @Tags tasks
// @Produce json
// @Param id path string true "Task ID"
// @Success 200 {object} taskResponse
// @Failure 400 {object} errorResponse
// @Failure 401 {object} errorResponse
// @Failure 403 {object} errorResponse
// @Failure 404 {object} errorResponse
// @Failure 503 {object} errorResponse
// @Failure 504 {object} errorResponse
// @Router /tasks/{id} [GET]
// @Security BearerAuth
func (h *TaskHandler) GetTask(w http.ResponseWriter, r *http.Request) {
	requesterID := middlewares.GetUserID(r)
	if requesterID == "" {
		RespondError(w, r, h.logger, domain.ErrUnauthorized)
		return
	}

	taskID := r.PathValue("id")

	task, err := h.usercase.GetTask(r.Context(), taskID, requesterID)
	if err != nil {
		RespondError(w, r, h.logger, err)
		return
	}

	if err := ResponseJSON(w, http.StatusOK, toTaskResponse(task)); err != nil {
		h.logger.ErrorContext(
			r.Context(),
			"write task response error",
			"error", err,
			"method", r.Method,
			"path", r.URL.Path,
		)
		return
	}
}

// ListByProjectID returns all tasks for a given project ID
//
// @Summary List tasks by project ID
// @Description Returns all tasks for a given project ID
// @Tags tasks
// @Produce json
// @Param id path string true "Project ID"
// @Success 200 {object} PaginatedResponse[taskResponse]
// @Failure 400 {object} errorResponse
// @Failure 401 {object} errorResponse
// @Failure 403 {object} errorResponse
// @Failure 404 {object} errorResponse
// @Failure 503 {object} errorResponse
// @Failure 504 {object} errorResponse
// @Router /projects/{id}/tasks [GET]
// @Security BearerAuth
func (h *TaskHandler) ListByProjectID(w http.ResponseWriter, r *http.Request) {
	requesterID := middlewares.GetUserID(r)
	if requesterID == "" {
		RespondError(w, r, h.logger, domain.ErrUnauthorized)
		return
	}

	projectID := r.PathValue("id")
	tasks, err := h.usercase.ListByProjectID(r.Context(), projectID, requesterID)
	if err != nil {
		RespondError(w, r, h.logger, err)
		return
	}
	response := make([]taskResponse, len(tasks))
	for i, task := range tasks {
		response[i] = toTaskResponse(task)
	}
	if err := ResponseJSON(w, http.StatusOK, PaginatedResponse[taskResponse]{
		Data:    response,
		HasMore: false,
	}); err != nil {
		h.logger.ErrorContext(
			r.Context(),
			"get task response error",
			"error", err,
			"method", r.Method,
			"path", r.URL.Path,
		)
		return
	}
}

// Assign assigns a task to a user
//
// @Summary Assign a task to a user
// @Description Assigns a task to a user
// @Tags tasks
// @Accept json
// @Produce json
// @Param id path string true "Task ID"
// @Param req body assignTaskRequest true "Assign Task Request"
// @Success 200 {object} taskResponse
// @Failure 400 {object} errorResponse
// @Failure 401 {object} errorResponse
// @Failure 403 {object} errorResponse
// @Failure 404 {object} errorResponse
// @Failure 503 {object} errorResponse
// @Failure 504 {object} errorResponse
// @Router /tasks/{id}/assign [PUT]
// @Security BearerAuth
func (h *TaskHandler) Assign(w http.ResponseWriter, r *http.Request) {
	requesterID := middlewares.GetUserID(r)
	if requesterID == "" {
		RespondError(w, r, h.logger, domain.ErrUnauthorized)
		return
	}
	taskID := r.PathValue("id")

	var req assignTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		RespondError(w, r, h.logger, domain.ErrInvalidInput)
		return
	}

	if err := h.validator.Validate(req); err != nil {
		if err := RespondValidationError(w, err); err != nil {
			h.logger.ErrorContext(
				r.Context(),
				"validation error",
				"error", err,
				"method", r.Method,
				"path", r.URL.Path,
			)
		}
		return
	}

	tasks, err := h.usercase.Assign(r.Context(), taskID, req.AssigneeID, requesterID)
	if err != nil {
		RespondError(w, r, h.logger, err)
		return
	}
	if err := ResponseJSON(w, http.StatusOK, toTaskResponse(tasks)); err != nil {
		h.logger.ErrorContext(
			r.Context(),
			"write task response error",
			"error", err,
			"method", r.Method,
			"path", r.URL.Path,
		)
		return
	}
}

// UpdateStatus updates the status of a task using the command repository.
//
// @Summary Update task status
// @Description Updates the status of a task by its ID
// @Tags tasks
// @Accept json
// @Produce json
// @Param id path string true "Task ID"
// @Param request body updateStatusRequest true "Update status request"
// @Success 200 {object} taskResponse
// @Failure 400 {object} errorResponse
// @Failure 401 {object} errorResponse
// @Failure 403 {object} errorResponse
// @Failure 404 {object} errorResponse
// @Failure 503 {object} errorResponse
// @Failure 504 {object} errorResponse
// @Router /tasks/{id}/status [PUT]
// @Security BearerAuth
func (h *TaskHandler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	requesterID := middlewares.GetUserID(r)
	if requesterID == "" {
		RespondError(w, r, h.logger, domain.ErrUnauthorized)
		return
	}
	taskID := r.PathValue("id")
	var req updateStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		RespondError(w, r, h.logger, domain.ErrInvalidInput)
		return
	}

	if err := h.validator.Validate(req); err != nil {
		if err := RespondValidationError(w, err); err != nil {
			h.logger.ErrorContext(
				r.Context(),
				"write validation error",
				"error", err,
				"method", r.Method,
				"path", r.URL.Path,
			)
		}
		return
	}
	task, err := h.usercase.UpdateTaskStatus(r.Context(), taskID, req.Status, requesterID)
	if err != nil {
		RespondError(w, r, h.logger, err)
		return
	}
	if err := ResponseJSON(w, http.StatusOK, toTaskResponse(task)); err != nil {
		h.logger.ErrorContext(
			r.Context(),
			"write task response error",
			"error", err,
			"method", r.Method,
			"path", r.URL.Path,
		)
		return
	}
}
