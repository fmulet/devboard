package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/fmulet/devboard/services/workspace/internal/auth"
	"github.com/fmulet/devboard/services/workspace/internal/config"
	"github.com/fmulet/devboard/services/workspace/internal/handler"
	"github.com/fmulet/devboard/services/workspace/internal/middlewares"
	"github.com/fmulet/devboard/services/workspace/internal/repository/postgres"
	"github.com/fmulet/devboard/services/workspace/internal/server"
	"github.com/fmulet/devboard/services/workspace/internal/usecase"
	"github.com/fmulet/devboard/services/workspace/internal/validator"
)

func main() {
	if err := run(); err != nil {
		slog.Error("Error al iniciar el servidor en Workspace Service", slog.Any("error", err))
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

	workspaceRepository := postgres.NewWorkspaceRepository(pool)
	projectRepository := postgres.NewProjectRepository(pool)

	workspaceUseCase := usecase.NewWorkspaceUseCase(workspaceRepository)
	projectUseCase := usecase.NewProjectUseCase(projectRepository, workspaceRepository)
	validate := validator.NewValidator()

	workspaceHandler := handler.NewWorkspaceHandler(
		workspaceUseCase,
		validate,
		logger,
	)

	projectHandler := handler.NewProjectHandler(
		projectUseCase,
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
			_, _ = writer.Write([]byte(`{"status": "ok","service": "workspace"}`))
		},
		))

	srv.RegisterRoutes("POST /api/v1/workspaces",
		middlewares.Chain(
			http.HandlerFunc(workspaceHandler.Create),
			authMiddlewares))
	srv.RegisterRoutes("GET /api/v1/workspaces/{id}",
		middlewares.Chain(
			http.HandlerFunc(workspaceHandler.Get),
			authMiddlewares))
	srv.RegisterRoutes("GET /api/v1/workspaces",
		middlewares.Chain(
			http.HandlerFunc(workspaceHandler.List),
			authMiddlewares))
	srv.RegisterRoutes("POST /api/v1/workspaces/{id}/members",
		middlewares.Chain(
			http.HandlerFunc(workspaceHandler.AddMember),
			authMiddlewares))
	srv.RegisterRoutes("GET /api/v1/workspaces/{id}/members",
		middlewares.Chain(
			http.HandlerFunc(workspaceHandler.ListMembers),
			authMiddlewares))
	srv.RegisterRoutes("DELETE /api/v1/workspaces/{id}/members/{userID}",
		middlewares.Chain(
			http.HandlerFunc(workspaceHandler.RemoveMember),
			authMiddlewares))

	srv.RegisterRoutes("POST /api/v1/projects",
		middlewares.Chain(
			http.HandlerFunc(projectHandler.Create),
			authMiddlewares))
	srv.RegisterRoutes("GET /api/v1/projects/{id}",
		middlewares.Chain(
			http.HandlerFunc(projectHandler.Get),
			authMiddlewares))
	srv.RegisterRoutes("GET /api/v1/workspaces/{id}/projects",
		middlewares.Chain(
			http.HandlerFunc(projectHandler.ListByWorkspace),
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
	logger.Info("Se inició WORKSPACE SERVICE", slog.String("addr", cfg.HTTPAddr))
	return srv.Start()
}
