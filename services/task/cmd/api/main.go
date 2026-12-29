package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/fmulet/devboard/services/task/internal/auth"
	"github.com/fmulet/devboard/services/task/internal/client/workspace"
	"github.com/fmulet/devboard/services/task/internal/config"
	"github.com/fmulet/devboard/services/task/internal/handler"
	"github.com/fmulet/devboard/services/task/internal/middlewares"
	"github.com/fmulet/devboard/services/task/internal/repository/postgres"
	"github.com/fmulet/devboard/services/task/internal/server"
	"github.com/fmulet/devboard/services/task/internal/usecase"
	"github.com/fmulet/devboard/services/task/internal/validator"
)

func main() {
	if err := run(); err != nil {
		slog.Error("Error al iniciar el servidor en Task Service", slog.Any("error", err))
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	ctx := context.Background()

	pool, err := postgres.NewPool(
		ctx,
		postgres.Config{
			URL:             cfg.DatabaseURL,
			MaxConns:        10,
			MinConns:        2,
			MaxConnLifetime: time.Hour,
			MaxConnIdleTime: 30 * time.Minute,
		})
	if err != nil {
		return err
	}
	defer pool.Close()

	logger.Info("La conexión a la base de datos fue establecida")
	tokenVerifier, err := auth.NewTokenVerifier([]byte(cfg.JWTSecret))
	if err != nil {
		return err
	}

	logger.Info("La verificación de tokens JWT fue configurada")

	taskRepository := postgres.NewTaskRepository(pool)
	commentRepository := postgres.NewCommentRepository(pool)

	workspaceGRPCClient, err := workspace.NewClient(cfg.WorkspaceGRPCTarget, cfg.WorkspaceGRPCTimeout, logger)
	if err != nil {
		return err
	}

	defer func() {
		if err := workspaceGRPCClient.Close(); err != nil {
			logger.Error("Falló al cerrar workspace client", slog.Any("error", err))
		}
	}()

	taskUseCase := usecase.NewTaskUseCase(taskRepository, taskRepository, workspaceGRPCClient)
	commentUseCase := usecase.NewCommentUseCase(commentRepository, taskRepository)
	validate := validator.NewValidator()

	taskHandler := handler.NewTaskHandler(
		taskUseCase,
		validate,
		logger,
	)

	commentHandler := handler.NewCommentHandler(
		commentUseCase,
		validate,
		logger,
	)

	srv := server.New(cfg.HTTPAddr,
		server.WithLogger(logger),
		server.WithReadTimeout(15*time.Second),
		server.WithWriteTimeout(30*time.Second))

	authMiddlewares := middlewares.RequireAuth(tokenVerifier, logger)

	srv.RegisterRoutes("GET /health",
		http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
			writer.Header().Set("Content-Type", "application/json")
			writer.WriteHeader(http.StatusOK)
			_, _ = writer.Write([]byte(`{"status": "ok","service": "task"}`))
		},
		))

	srv.RegisterRoutes("POST /api/v1/tasks",
		middlewares.Chain(
			http.HandlerFunc(taskHandler.Create),
			authMiddlewares))
	srv.RegisterRoutes("GET /api/v1/tasks/{id}",
		middlewares.Chain(
			http.HandlerFunc(taskHandler.GetTask),
			authMiddlewares))
	srv.RegisterRoutes("PUT /api/v1/tasks/{id}/assign",
		middlewares.Chain(
			http.HandlerFunc(taskHandler.Assign),
			authMiddlewares))
	srv.RegisterRoutes("GET /api/v1/projects/{id}/tasks",
		middlewares.Chain(
			http.HandlerFunc(taskHandler.ListByProjectID),
			authMiddlewares))
	srv.RegisterRoutes("PUT /api/v1/tasks/{id}/status",
		middlewares.Chain(
			http.HandlerFunc(taskHandler.UpdateStatus),
			authMiddlewares))

	srv.RegisterRoutes("POST /api/v1/tasks/{id}/comments",
		middlewares.Chain(
			http.HandlerFunc(commentHandler.Create),
			authMiddlewares))
	srv.RegisterRoutes("DELETE /api/v1/comments/{id}",
		middlewares.Chain(
			http.HandlerFunc(commentHandler.Delete),
			authMiddlewares))
	srv.RegisterRoutes("GET /api/v1/tasks/{id}/comments",
		middlewares.Chain(
			http.HandlerFunc(commentHandler.ListByTask),
			authMiddlewares))

	srv.Use(middlewares.SecurityHeaders(middlewares.SecurityConfig{
		AllowedOrigins: []string{
			"http://localhost:3000",
			"http://localhost:5173",
		},
	},
	),
	)

	srv.Use(middlewares.Logger(logger))
	srv.Use(middlewares.Recovery(logger))
	logger.Info("Se inició TASK SERVICE", slog.String("addr", cfg.HTTPAddr))
	return srv.Start()
}
