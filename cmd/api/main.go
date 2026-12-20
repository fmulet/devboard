// Package main is the entry point for the API server.
package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"time"

	_ "github.com/fmulet/devboard/docs"
	"github.com/fmulet/devboard/internal/auth"
	"github.com/fmulet/devboard/internal/handler"
	"github.com/fmulet/devboard/internal/logger"
	"github.com/fmulet/devboard/internal/middlewares"
	"github.com/fmulet/devboard/internal/notification"
	pgrepo "github.com/fmulet/devboard/internal/repository/postgres"
	"github.com/fmulet/devboard/internal/server"
	"github.com/fmulet/devboard/internal/usecase"
	httpSwagger "github.com/swaggo/http-swagger"

	"github.com/fmulet/devboard/internal/validator"
)

// @title DevBoard API
// @version 1.0
// @description API for managing DevBoard resources.
// @contact.name DevBoard
// @host localhost:8080
// @BasePath /api/v1

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Use a Bearer token for authentication.
func main() {
	log := setupLogger()

	dbURL := os.Getenv("DATABASE_URL")

	pool, err := pgrepo.NewPool(context.Background(), pgrepo.Config{
		URL:             dbURL,
		MaxConns:        25,
		MinConns:        5,
		MaxConnLifetime: 1 * time.Hour,
		MaxConnIdleTime: 30 * time.Minute,
	})
	if err != nil {
		log.Error("failed to create pool", slog.Any("error", err))
		os.Exit(1)
	}
	defer pool.Close()

	jwtSecret := os.Getenv("JWT_SECRET")
	refreshTokenDuration := 7 * 24 * time.Hour

	jwtManager, err := auth.NewJWTManager(auth.JWTConfig{
		SecretKey:            []byte(jwtSecret),
		AccessTokenDuration:  15 * time.Minute,
		RefreshTokenDuration: refreshTokenDuration,
	})
	if err != nil {
		log.Error("failed to create jwt manager", slog.Any("error", err))
		os.Exit(1)
	}

	taskRepo := pgrepo.NewTaskRepository(pool)
	workspaceRepo := pgrepo.NewWorkspaceRepository(pool)
	projectRepo := pgrepo.NewProjectRepository(pool)
	commentRepo := pgrepo.NewCommentRepository(pool)

	taskUseCase := usecase.NewTaskUseCase(taskRepo, taskRepo)
	workspaceUseCase := usecase.NewWorkspaceUseCase(workspaceRepo)
	projectUseCase := usecase.NewProjectUseCase(projectRepo, workspaceRepo)
	commentUseCase := usecase.NewCommentUseCase(commentRepo, taskRepo)

	validate := validator.NewValidator()

	healthHandler := handler.NewHealthHandler()
	taskHandler := handler.NewTaskHandler(taskUseCase, validate, log)
	workspaceHandler := handler.NewWorkspaceHandler(workspaceUseCase, validate, log)
	projectHandler := handler.NewProjectHandler(projectUseCase, validate, log)
	commentHandler := handler.NewCommentHandler(commentUseCase, validate, log)

	notifier := notification.NewLogNotifier(log)
	_ = notifier
	_ = validate

	srv := server.New(":8080",
		server.WithLogger(log),
	)

	authMW := middlewares.RequireAuth(jwtManager, log)

	srv.RegisterRoutes("GET /docs/", httpSwagger.WrapHandler)
	srv.RegisterRoutes("GET /health/", healthHandler)

	srv.RegisterRoutes("POST /api/v1/tasks", middlewares.Chain(http.HandlerFunc(taskHandler.Create), authMW))
	srv.RegisterRoutes("PUT /api/v1/tasks/{id}/status", middlewares.Chain(http.HandlerFunc(taskHandler.UpdateStatus), authMW))
	srv.RegisterRoutes("GET /api/v1/tasks/{id}", middlewares.Chain(http.HandlerFunc(taskHandler.GetTask), authMW))
	srv.RegisterRoutes("GET /api/v1/projects/{id}/tasks", middlewares.Chain(http.HandlerFunc(taskHandler.ListByProjectID), authMW))
	srv.RegisterRoutes("PUT /api/v1/tasks/{id}/assign", middlewares.Chain(http.HandlerFunc(taskHandler.Assign), authMW))
	srv.RegisterRoutes("POST /api/v1/projects", middlewares.Chain(http.HandlerFunc(projectHandler.Create), authMW))
	srv.RegisterRoutes("GET /api/v1/projects/{id}", middlewares.Chain(http.HandlerFunc(projectHandler.Get), authMW))
	srv.RegisterRoutes("GET /api/v1/workspaces/{id}/projects", middlewares.Chain(http.HandlerFunc(projectHandler.ListByWorkspace), authMW))
	srv.RegisterRoutes("POST /api/v1/tasks/{id}/comments", middlewares.Chain(http.HandlerFunc(commentHandler.Create), authMW))
	srv.RegisterRoutes("GET /api/v1/tasks/{id}/comments", middlewares.Chain(http.HandlerFunc(commentHandler.ListByTask), authMW))
	srv.RegisterRoutes("DELETE /api/v1/comments/{id}", middlewares.Chain(http.HandlerFunc(commentHandler.Delete), authMW))
	srv.RegisterRoutes("POST /api/v1/workspaces", middlewares.Chain(http.HandlerFunc(workspaceHandler.Create), authMW))
	srv.RegisterRoutes("GET /api/v1/workspaces/{id}", middlewares.Chain(http.HandlerFunc(workspaceHandler.Get), authMW))
	srv.RegisterRoutes("GET /api/v1/workspaces", middlewares.Chain(http.HandlerFunc(workspaceHandler.List), authMW))
	srv.RegisterRoutes("POST /api/v1/workspaces/{id}/members", middlewares.Chain(http.HandlerFunc(workspaceHandler.AddMember), authMW))
	srv.RegisterRoutes("DELETE /api/v1/workspaces/{id}/members/{userID}", middlewares.Chain(http.HandlerFunc(workspaceHandler.RemoveMember), authMW))
	srv.RegisterRoutes("GET /api/v1/workspaces/{id}/members", middlewares.Chain(http.HandlerFunc(workspaceHandler.ListMembers), authMW))

	srv.UseChain(
		middlewares.Recovery(log),
		middlewares.Logger(log),
		middlewares.SecurityHeaders(middlewares.SecurityConfig{
			AllowedOrigins: []string{"http://localhost:3000", "http://localhost:5173"},
		}),
	)

	if err := srv.Start(); err != nil {
		log.Error("Error al iniciar el servidor", slog.String("error", err.Error()))
		os.Exit(1)
	}
}

func setupLogger() *slog.Logger {
	if os.Getenv("GO_ENV") == "production" {
		return logger.NewLogger(logger.ProductionConfig())
	}
	return logger.NewLogger(logger.DefaultConfig())
}
