// Package server provides the HTTP server for the DevBoard application.
package server

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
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
	server.logger.Info("Server starting...", slog.String("addr", server.httpServer.Addr))
	err := server.httpServer.ListenAndServe()

	if err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("serve http: %w", err)
	}
	return nil
}

func (server *Server) Shutdown(ctx context.Context) error {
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

func (server *Server) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	server.mux.ServeHTTP(writer, request)
}

// Use applies a middleware to the server.
func (server *Server) Use(middleware func(http.Handler) http.Handler) {
	server.httpServer.Handler = middleware(server.httpServer.Handler)
}

// UseChain applies a chain of middlewares to the server.
/* func (server *Server) UseChain(middlewaresParams ...middlewares.Middleware) {
	server.httpServer.Handler = middlewares.Chain(server.httpServer.Handler, middlewaresParams...)
} */
