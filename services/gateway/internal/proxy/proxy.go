package proxy

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"time"
)

func New(
	target *url.URL,
	responseHeaderTimeout time.Duration,
	logger *slog.Logger,
) *httputil.ReverseProxy {
	transport := http.DefaultTransport.(*http.Transport).Clone()

	transport.DialContext = (&net.Dialer{
		Timeout:   3 * time.Second,
		KeepAlive: 30 * time.Second,
	}).DialContext

	transport.TLSHandshakeTimeout = 3 * time.Second
	transport.ResponseHeaderTimeout = responseHeaderTimeout

	return &httputil.ReverseProxy{
		Transport: transport,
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
			problem := problemDetails{
				Type:     "https://httpstatuses.com/errors/bad-gateway",
				Title:    "Error de comunicación con el servicio de destino",
				Status:   http.StatusBadGateway,
				Detail:   "No se pudo comunicar con el servicio de destino",
				Instance: r.URL.Path,
			}

			var networkError net.Error

			if errors.Is(err, context.DeadlineExceeded) || errors.As(err, &networkError) && networkError.Timeout() {
				problem.Type = "https://httpstatuses.com/errors/bad-gateway-timeout"
				problem.Title = "Tiempo de espera agotado"
				problem.Status = http.StatusGatewayTimeout
				problem.Detail = "El servicio de destino no responde dentro del tiempo permitido"
			}

			logger.ErrorContext(
				r.Context(),
				"falló comunicado con servicio de destino",
				slog.String("upstream", target.Host),
				slog.String("request_id", r.Header.Get("X-Request-ID")),
				slog.String("method", r.Method),
				slog.String("path", r.URL.Path),
				slog.Int("status", problem.Status),
				slog.Any("error", err),
			)

			writeProblem(
				w, r, logger, problem,
			)
		},
		ErrorLog: slog.NewLogLogger(
			logger.Handler(),
			slog.LevelError,
		),
	}
}
