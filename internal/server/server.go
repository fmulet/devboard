// Package server provides the HTTP server for the DevBoard application.
package server

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/fmulet/devboard/internal/middlewares"
)

// Server is the HTTP server for the DevBoard application.
type Server struct {
	httpServer *http.Server
	mux        *http.ServeMux
	logger     *slog.Logger
}

// New creates a new Server instance with the given address.
func New(addr string, options ...Option) *Server {

	cfg := defaultConfig()
	for _, opt := range options {
		opt(&cfg)
	}

	mux := http.NewServeMux()
	httpServer := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadTimeout:       cfg.readTimeout,
		WriteTimeout:      cfg.writeTimeout,
		IdleTimeout:       cfg.idleTimeout,
		ReadHeaderTimeout: cfg.readHeaderTimeout,
	}
	return &Server{
		httpServer: httpServer,
		mux:        mux,
		logger:     cfg.logger,
	}
}

// Start starts the HTTP server.
func (server *Server) Start() error {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGTERM, syscall.SIGINT)
	defer signal.Stop(quit)

	serveErr := make(chan error, 1)
	go func() {
		server.logger.Info("Server started", slog.String("addr", server.httpServer.Addr))
		if err := server.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			serveErr <- err
		}
	}()

	select {
	case err := <-serveErr:
		return err
	case sig := <-quit:
		server.logger.Info("Server stopped", slog.String("signal", sig.String()))

	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.httpServer.Shutdown(ctx); err != nil {
		server.logger.Error("Server shutdown error", slog.Any("error", err.Error()))
		return err
	}

	server.logger.Info("Server stopped")
	return nil
}

// RegisterRoutes registers a new route with the server.
func (server *Server) RegisterRoutes(pattern string, handler http.Handler) {
	server.mux.Handle(pattern, handler)
}

func (server *Server) ServeHTTP(writter http.ResponseWriter, request *http.Request) {
	server.mux.ServeHTTP(writter, request)
}

// Use applies a middleware to the server.
func (server *Server) Use(middleware func(http.Handler) http.Handler) {
	server.httpServer.Handler = middleware(server.httpServer.Handler)
}

// UseChain applies a chain of middlewares to the server.
func (server *Server) UseChain(middlewaresParams ...middlewares.Middleware) {
	server.httpServer.Handler = middlewares.Chain(server.httpServer.Handler, middlewaresParams...)
}
