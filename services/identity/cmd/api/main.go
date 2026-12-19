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
	"github.com/fmulet/devboard/services/identity/internal/repository/postgres"
	"github.com/fmulet/devboard/services/identity/internal/server"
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

	srv := server.New(cfg.HTTPAddr,
		server.WithLogger(logger),
		server.WithReadTimeout(15*time.Second),
		server.WithWriteTimeout(30*time.Second))

	srv.RegisterRoutes("GET /health",
		http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
			writer.Header().Set("Content-Type", "application/json")
			writer.WriteHeader(http.StatusOK)
			_, _ = writer.Write([]byte(`{"status": "ok","service": "identity"}`))
		},
		))
	logger.Info("Se inició IDENTITY SERVICE", slog.String("addr", cfg.HTTPAddr))
	return srv.Start()
}
