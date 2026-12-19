package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/fmulet/devboard/services/identity/internal/auth"
	"github.com/fmulet/devboard/services/identity/internal/domain"
	"github.com/fmulet/devboard/services/identity/internal/usecase"
	"github.com/fmulet/devboard/services/identity/internal/validator"
)

// UserHandler handles user-related requests
type UserHandler struct {
	usecase   *usecase.UserUseCase
	validator *validator.Validator
	logger    *slog.Logger
}

// NewUserHandler creates a new UserHandler
func NewUserHandler(usecase *usecase.UserUseCase, validator *validator.Validator, logger *slog.Logger) *UserHandler {
	return &UserHandler{
		usecase:   usecase,
		validator: validator,
		logger:    logger,
	}
}

type createUserRequest struct {
	Name     string `json:"name" validate:"required,min=2,max=100"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8,max=100"`
}

type userResponse struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
}

// Create handles the creation of a new user
//
// @Summary Create a new user
// @Description Create a new user with the provided details
// @Tags users
// @Accept json
// @Produce json
// @Param request body createUserRequest true "User details"
// @Success 201 {object} userResponse
// @Failure 400 {object} errorResponse
// @Router /users [post]
func (h *UserHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		RespondError(w, r, h.logger, domain.ErrInvalidInput)
		return
	}

	if err := h.validator.Validate(req); err != nil {
		if err := RespondValidationError(w, err); err != nil {
			h.logger.ErrorContext(r.Context(), "response json error validate", "err", err, "method", r.Method, "path", r.URL.Path)
		}
		return
	}

	passwordHash, err := auth.HashPassword(req.Password)
	if err != nil {
		RespondError(w, r, h.logger, domain.ErrInternalServerError)
		return
	}

	user, err := h.usecase.Create(r.Context(), req.Email, req.Name, passwordHash)
	if err != nil {
		RespondError(w, r, h.logger, err)
		return
	}

	if err := ResponseJSON(w, http.StatusCreated, userResponse{
		ID:    user.ID,
		Email: req.Email,
		Name:  req.Name,
	}); err != nil {
		h.logger.ErrorContext(r.Context(), "response json err", "err", err, "method", r.Method, "path", r.URL.Path)
	}
}

// GetUser handles the retrieval of a user by ID
//
// @Summary Get a user by ID
// @Description Get a user by ID
// @Tags users
// @Accept json
// @Produce json
// @Param id path string true "User ID"
// @Success 200 {object} userResponse
// @Failure 400 {object} errorResponse
// @Router /users/{id} [get]
func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	userID := r.PathValue("id")

	user, err := h.usecase.GetByID(r.Context(), userID)
	if err != nil {
		RespondError(w, r, h.logger, err)
		return
	}

	if err := ResponseJSON(w, http.StatusOK, userResponse{
		ID:    user.ID,
		Email: user.Email,
		Name:  user.Name,
	}); err != nil {
		h.logger.ErrorContext(r.Context(), "response json err", "err", err, "method", r.Method, "path", r.URL.Path)
	}
}
