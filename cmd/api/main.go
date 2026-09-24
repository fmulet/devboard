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
	"github.com/fmulet/devboard/internal/cache"
	"github.com/fmulet/devboard/internal/handler"
	"github.com/fmulet/devboard/internal/logger"
	"github.com/fmulet/devboard/internal/middlewares"
	"github.com/fmulet/devboard/internal/notification"
	pgrepo "github.com/fmulet/devboard/internal/repository/postgres"
	"github.com/fmulet/devboard/internal/server"
	"github.com/fmulet/devboard/internal/usecase"

	"github.com/fmulet/devboard/internal/validator"
	httpSwagger "github.com/swaggo/http-swagger"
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
	redisAddr := os.Getenv("REDIS_ADDR")

	if dbURL == "" {
		log.Error("DATABASE_URL not set")
		return
	}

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

	log.Info("pool created successfully")

	redisClient, err := cache.NewClient(context.Background(), cache.Config{
		Addr:    redisAddr,
		Timeout: 5 * time.Second,
	})

	if err != nil {
		log.Error("failed to create redis client", slog.Any("error", err))
		os.Exit(1)
	}
	defer func() {
		if err := redisClient.Close(); err != nil {
			log.Error("failed to close redis client", slog.Any("error", err))
		}
	}()

	log.Info("redis client created successfully")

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

	tokenStore := auth.NewTokenStore(redisClient)

	userRepo := pgrepo.NewUserRepository(pool)
	taskRepo := pgrepo.NewTaskRepository(pool)
	workspaceRepo := pgrepo.NewWorkspaceRepository(pool)
	projectRepo := pgrepo.NewProjectRepository(pool)
	commentRepo := pgrepo.NewCommentRepository(pool)

	userUseCase := usecase.NewUserUseCase(userRepo)
	taskUseCase := usecase.NewTaskUseCase(taskRepo, taskRepo)
	workspaceUseCase := usecase.NewWorkspaceUseCase(workspaceRepo)
	projectUseCase := usecase.NewProjectUseCase(projectRepo, workspaceRepo)
	commentUseCase := usecase.NewCommentUseCase(commentRepo, taskRepo)
	authUseCase := usecase.NewAuthUseCase(userRepo, jwtManager, tokenStore, refreshTokenDuration)

	validate := validator.NewValidator()

	healthHandler := handler.NewHealthHandler()
	userHandler := handler.NewUserHandler(userUseCase, validate, log)
	taskHandler := handler.NewTaskHandler(taskUseCase, validate, log)
	workspaceHandler := handler.NewWorkspaceHandler(workspaceUseCase, validate, log)
	projectHandler := handler.NewProjectHandler(projectUseCase, validate, log)
	commentHandler := handler.NewCommentHandler(commentUseCase, validate, log)
	authHandler := handler.NewAuthHandler(authUseCase, validate, log)

	notifier := notification.NewLogNotifier(log)
	_ = notifier
	_ = validate

	srv := server.New(":8080",
		server.WithLogger(log),
	)

	authMW := middlewares.RequireAuth(jwtManager, log)

	srv.RegisterRoutes("GET /health", healthHandler)
	srv.RegisterRoutes("GET /docs/", httpSwagger.WrapHandler)
	srv.RegisterRoutes("POST /api/v1/auth/register", http.HandlerFunc(authHandler.Register))
	srv.RegisterRoutes("POST /api/v1/auth/login", http.HandlerFunc(authHandler.Login))
	srv.RegisterRoutes("POST /api/v1/auth/refresh", http.HandlerFunc(authHandler.Refresh))
	srv.RegisterRoutes("POST /api/v1/auth/logout", http.HandlerFunc(authHandler.Logout))
	srv.RegisterRoutes("GET /api/v1/users/{id}", http.HandlerFunc(userHandler.GetUser))
	srv.RegisterRoutes("POST /api/v1/users", http.HandlerFunc(userHandler.Create))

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
