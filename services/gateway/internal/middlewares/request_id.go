package middlewares

import (
	"crypto/rand"
	"log/slog"
	"net/http"
	"time"
)

const RequestIDHeader = "X-Request-ID"

func RequestID(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(h http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requestID := rand.Text()
			start := time.Now()

			r.Header.Set(RequestIDHeader, requestID)
			w.Header().Set(RequestIDHeader, requestID)

			defer func() {
				logger.InfoContext(
					r.Context(),
					"solicitud procesada por Gateway",
					slog.String("request_id", requestID),
					slog.String("method", r.Method),
					slog.String("path", r.URL.Path),
					slog.Duration("duration", time.Since(start)),
				)
			}()
			h.ServeHTTP(w, r)
		})
	}
}
