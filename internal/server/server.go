// Package server wires the fasthttp server, router and handlers together and
// owns the service lifecycle (start + graceful shutdown).
//
// Performance note: the HTTP stack is built on valyala/fasthttp rather than
// net/http. fasthttp reuses request/response objects from sync.Pools and works
// on raw byte slices, avoiding the per-request allocations and goroutine churn
// of net/http. fasthttp/router adds a radix-tree router on top with the same
// zero-allocation philosophy.
package server

import (
	"context"

	"github.com/fasthttp/router"
	"github.com/rs/zerolog"
	"github.com/valyala/fasthttp"

	"github.com/gora-games/fast/internal/config"
)

// Server owns the underlying fasthttp.Server and its configuration.
type Server struct {
	cfg config.Config
	log zerolog.Logger
	srv *fasthttp.Server
}

// New constructs a Server with performance-oriented fasthttp settings and a
// router bound to the service handlers.
func New(cfg config.Config, log zerolog.Logger) *Server {
	s := &Server{cfg: cfg, log: log}

	h := newHandlers(log)

	r := router.New()
	r.GET("/health", h.health)
	r.GET("/healthz", h.health)
	// Application route stub — replace with real handlers.
	r.GET("/api/v1/ping", h.ping)

	s.srv = &fasthttp.Server{
		Handler:      r.Handler,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
		IdleTimeout:  cfg.IdleTimeout,
		TCPKeepalive: true,
		// Omit the default "Server: fasthttp" header to shave bytes off every
		// response.
		NoDefaultServerHeader: true,
		// Route fasthttp's internal errors through the structured logger.
		Logger: &fasthttpLogger{log: log},
	}

	return s
}

// Run starts listening and blocks until ctx is canceled, then performs a
// graceful shutdown bounded by ShutdownTimeout. It returns nil on a clean
// shutdown.
func (s *Server) Run(ctx context.Context) error {
	errCh := make(chan error, 1)
	go func() {
		s.log.Info().Str("addr", s.cfg.Addr).Msg("http server listening")
		if err := s.srv.ListenAndServe(s.cfg.Addr); err != nil {
			errCh <- err
		}
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		s.log.Info().Msg("shutdown signal received, draining connections")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), s.cfg.ShutdownTimeout)
		defer cancel()
		// ShutdownWithContext stops accepting new connections and waits for
		// in-flight requests to finish (or the context to expire).
		return s.srv.ShutdownWithContext(shutdownCtx)
	}
}

// fasthttpLogger adapts zerolog to the fasthttp.Logger interface so the
// server's internal errors are emitted through the structured logger.
type fasthttpLogger struct {
	log zerolog.Logger
}

func (l *fasthttpLogger) Printf(format string, args ...any) {
	l.log.Error().Msgf(format, args...)
}
