// Package handler contains HTTP handlers for the DevBoard API.
package handler

// Package handler contains HTTP handlers for the DevBoard API.
import (
	"encoding/json"
	"net/http"
)

// HealthHandler is a handler that returns the health status of the server.
type HealthHandler struct{}

// NewHealthHandler creates a new HealthHandler.
func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

// healthResponse is the response body for the health endpoint.
type healthResponse struct {
	Status  string `json:"status"`
	Version string `json:"version"`
}

// ServeHTTP handles the health endpoint.
//
// @Summary Health Check
// @Description Returns the health status of the server.
// @Tags system
// @Produce json
// @Success 200 {object} healthResponse
// @Router /health [get]
func (handle *HealthHandler) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	resp := healthResponse{
		Status:  "ok",
		Version: "1.0.0",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(resp); err != nil {
		return
	}
}
