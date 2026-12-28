package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/fmulet/devboard/services/identity/internal/auth"
	"github.com/fmulet/devboard/services/identity/internal/cache"
	"github.com/fmulet/devboard/services/identity/internal/config"
	"github.com/fmulet/devboard/services/identity/internal/handler"
	"github.com/fmulet/devboard/services/identity/internal/middlewares"
	"github.com/fmulet/devboard/services/identity/internal/repository/postgres"
	"github.com/fmulet/devboard/services/identity/internal/server"
	"github.com/fmulet/devboard/services/identity/internal/usecase"
	"github.com/fmulet/devboard/services/identity/internal/validator"
)

const (
	accessTokenDuration  = 15 * time.Minute
	refreshTokenDuration = 7 * 24 * time.Hour
)

func main() {
	if err := run(); err != nil {
		slog.Error("Error al iniciar el servidor en Identity Service", slog.Any("error", err))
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

	redisClient, err := cache.NewClient(ctx, cache.Config{
		Addr:    cfg.RedisAddr,
		Timeout: 5 * time.Second,
	})
	if err != nil {
		return err
	}
	defer func() {
		if err := redisClient.Close(); err != nil {
			logger.Error("No se pudo cerrar la conexión a Redis",
				slog.Any("error", err))
		}
	}()
	logger.Info("La conexión a Redis fue establecida")

	jwtManager, err := auth.NewJWTManager(
		auth.JWTConfig{
			SecretKey:            []byte(cfg.JWTSecret),
			AccessTokenDuration:  accessTokenDuration,
			RefreshTokenDuration: refreshTokenDuration,
		})
	if err != nil {
		return err
	}

	tokenStore := auth.NewTokenStore(redisClient)

	userRepository := postgres.NewUserRepository(pool)

	userUseCase := usecase.NewUserUseCase(userRepository)

	authUseCase := usecase.NewAuthUseCase(
		userRepository,
		jwtManager,
		tokenStore,
		refreshTokenDuration,
	)

	validate := validator.NewValidator()

	authHandler := handler.NewAuthHandler(
		authUseCase,
		validate,
		logger,
	)

	userHandler := handler.NewUserHandler(
		userUseCase,
		validate,
		logger,
	)

	srv := server.New(cfg.HTTPAddr,
		server.WithLogger(logger),
		server.WithReadTimeout(15*time.Second),
		server.WithWriteTimeout(30*time.Second))

	// Routes registered through http.ServeMux.
	srv.RegisterRoutes("GET /health",
		http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
			writer.Header().Set("Content-Type", "application/json")
			writer.WriteHeader(http.StatusOK)
			_, _ = writer.Write([]byte(`{"status": "ok","service": "identity"}`))
		},
		))
	srv.RegisterRoutes("POST /api/v1/auth/register", http.HandlerFunc(authHandler.Register))
	srv.RegisterRoutes("POST /api/v1/auth/login", http.HandlerFunc(authHandler.Login))
	srv.RegisterRoutes("POST /api/v1/auth/refresh", http.HandlerFunc(authHandler.Refresh))
	srv.RegisterRoutes("POST /api/v1/auth/logout", http.HandlerFunc(authHandler.Logout))
	srv.RegisterRoutes("POST /api/v1/users", http.HandlerFunc(userHandler.Create))
	srv.RegisterRoutes("GET /api/v1/users/{id}", http.HandlerFunc(userHandler.GetUser))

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
	logger.Info("Se inició IDENTITY SERVICE", slog.String("addr", cfg.HTTPAddr))
	return srv.Start()
}
