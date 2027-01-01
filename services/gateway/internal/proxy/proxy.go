package proxy

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httputil"
	"net/url"
)

func New(
	target *url.URL,
	logger *slog.Logger,
) *httputil.ReverseProxy {
	return &httputil.ReverseProxy{
		Rewrite: func(request *httputil.ProxyRequest) {
			request.SetURL(target)
			request.Out.Header.Del("X-User-ID")
			request.Out.Header.Del("X-User-Role")
			request.SetXForwarded()
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			if errors.Is(r.Context().Err(), context.Canceled) {
				return
			}
			logger.ErrorContext(
				r.Context(),
				"falló comunicado con servicio de destino",
				slog.String("upstream", target.Host),
				slog.String("method", r.Method),
				slog.String("path", r.URL.Path),
				slog.Any("error", err),
			)

			writeProblem(
				w, r, logger, problemDetails{
					Type:     "https://httpstatuses.com/errors/bad-gateway",
					Title:    "Error de comunicación con el servicio de destino",
					Status:   http.StatusBadGateway,
					Detail:   "No se pudo comunicar con el servicio de destino",
					Instance: r.URL.Path,
				},
			)
		},
		ErrorLog: slog.NewLogLogger(
			logger.Handler(),
			slog.LevelError,
		),
	}
}
