package middlewares

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"

	"github.com/fmulet/devboard/services/workspace/internal/auth"
	"github.com/fmulet/devboard/services/workspace/internal/domain"
)

type contextKey string

const (
	claimsKey contextKey = "auth_claims"
)

type tokenVerifier interface {
	VerifyToken(token string) (*auth.Claims, error)
}

// RequireAuth is a middleware that requires a valid JWT token in the Authorization header.
func RequireAuth(verifier tokenVerifier, logger *slog.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token, err := extractBearerToken(r)
			if err != nil {
				respondAuthError(w, r, logger, http.StatusUnauthorized, "Unauthorized", "No proporcionaste un token de autenticación válido")
				return
			}

			claims, err := verifier.VerifyToken(token)
			if err != nil {
				respondAuthError(w, r, logger, http.StatusUnauthorized, "Unauthorized", "Token inválido")
				return
			}

			ctx := context.WithValue(r.Context(), claimsKey, claims)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func extractBearerToken(r *http.Request) (string, error) {
	token := r.Header.Get("Authorization")
	if token == "" {
		return "", domain.ErrUnauthorized
	}
	parts := strings.SplitN(token, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return "", domain.ErrUnauthorized
	}

	t := strings.TrimSpace(parts[1])

	if t == "" {
		return "", domain.ErrUnauthorized
	}
	return t, nil
}

// GetClaims returns the claims from the request context.
func GetClaims(r *http.Request) *auth.Claims {
	claims, _ := r.Context().Value(claimsKey).(*auth.Claims)
	if claims == nil {
		return nil
	}
	return claims
}

// GetUserID returns the user ID from the request context.
func GetUserID(r *http.Request) string {
	claims := GetClaims(r)
	if claims == nil {
		return ""
	}
	return claims.UserID
}

// RequireRole is a middleware that requires a specific role in the JWT token.
func RequireRole(role string, logger *slog.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if GetClaims(r) == nil {
				logger.ErrorContext(r.Context(), "unauthorized", slog.String("path", r.URL.Path))
				respondAuthError(w, r, logger, http.StatusUnauthorized, "Unauthorized", "No proporcionaste un token de autenticación válido")
				return
			}
			if GetClaims(r).Role != role {
				logger.ErrorContext(r.Context(), "forbidden", slog.String("path", r.URL.Path))
				respondAuthError(w, r, logger, http.StatusForbidden, "Forbidden", "No tienes permisos para acceder a este recurso")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func respondAuthError(
	w http.ResponseWriter,
	r *http.Request,
	logger *slog.Logger,
	status int,
	title string,
	detail string,
) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)

	response := struct {
		Type     string `json:"type"`
		Title    string `json:"title"`
		Status   int    `json:"status"`
		Detail   string `json:"detail"`
		Instance string `json:"instance"`
	}{
		Type:     "about:blank",
		Title:    title,
		Status:   status,
		Detail:   detail,
		Instance: r.URL.Path,
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		logger.ErrorContext(
			r.Context(),
			"error al escribir respuesta de autenticación",
			"error", err,
			"path", r.URL.Path,
		)
	}
}
