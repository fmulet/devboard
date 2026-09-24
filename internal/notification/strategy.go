// Package notification provides notification strategies for the DevBoard application.
package notification

import (
	"context"
	"log/slog"
)

// Notifier is an interface for sending notifications.
type Notifier interface {
	Notify(ctx context.Context, userID string, message string) error
}

// LogNotifier is a notifier that logs notifications using slog.
type LogNotifier struct {
	logger *slog.Logger
}

// NewLogNotifier creates a new LogNotifier with the given logger.
func NewLogNotifier(logger *slog.Logger) *LogNotifier {
	return &LogNotifier{logger: logger}
}

// Notify logs the notification message using the slog logger.
func (n *LogNotifier) Notify(ctx context.Context, userID string, message string) error {
	n.logger.InfoContext(ctx, "send notification", slog.String("userID", userID), slog.String("message", message))
	return nil
}

// NoOpNotifier is a notifier that does nothing.
type NoOpNotifier struct{}

// Notify does nothing and returns nil.
func (n *NoOpNotifier) Notify(_ context.Context, _ string, _ string) error {
	return nil
}
