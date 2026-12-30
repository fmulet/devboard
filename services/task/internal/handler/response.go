package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/fmulet/devboard/services/task/internal/domain"
	"github.com/fmulet/devboard/services/task/internal/validator"
)

type errorResponse struct {
	Error   string                      `json:"error"`
	Details []validator.ValidationError `json:"details,omitempty"`
}

// RespondError sends a JSON response with the given status and error message.
func RespondError(writer http.ResponseWriter, request *http.Request, logger *slog.Logger, err error) {
	var status int
	var message string

	switch {
	case errors.Is(err, domain.ErrNotFound):
		status = http.StatusNotFound
		message = "not found"
	case errors.Is(err, domain.ErrDependencyTimeout):
		status = http.StatusGatewayTimeout
		message = "dependency timeout"
	case errors.Is(err, domain.ErrDependencyUnavailable):
		status = http.StatusServiceUnavailable
		message = "dependency unavailable"
	case errors.Is(err, domain.ErrAlreadyExists):
		status = http.StatusConflict
		message = "already exists"
	case errors.Is(err, domain.ErrForbidden):
		status = http.StatusForbidden
		message = "forbidden"
	case errors.Is(err, domain.ErrInvalidInput):
		status = http.StatusBadRequest
		message = "invalid input"
	case errors.Is(err, domain.ErrUnauthorized):
		status = http.StatusUnauthorized
		message = "unauthorized"
	case errors.Is(err, domain.ErrTaskNotAssignable):
		status = http.StatusConflict
		message = "task not assignable"
	default:
		status = http.StatusInternalServerError
		message = "internal server error"
		logger.ErrorContext(request.Context(), "internal server error",
			slog.Any("error", err),
			slog.String("path", request.URL.Path))

	}

	respondJSON(writer, status, errorResponse{Error: message})
}

// ResponseJSON sends a JSON response with the given status and data.
func ResponseJSON(writer http.ResponseWriter, status int, data any) error {
	respondJSON(writer, status, data)
	return nil
}

// RespondValidationError sends a JSON response with the given status and validation errors.
func RespondValidationError(writer http.ResponseWriter, errors []validator.ValidationError) error {
	respondJSON(writer, http.StatusBadRequest, errorResponse{Error: "validation error", Details: errors})
	return nil
}

func respondJSON(writer http.ResponseWriter, status int, data any) {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(status)

	if data != nil {
		_ = json.NewEncoder(writer).Encode(data)
	}

	_, _ = writer.Write([]byte(""))
}
