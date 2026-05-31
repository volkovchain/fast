// Package config loads service configuration from the process environment.
//
// Performance note: configuration is read exactly once at startup directly
// from the environment. There is deliberately no config framework, no file
// watching and no reflection-based decoding — that keeps startup cheap and
// avoids pulling heavy dependencies into the binary.
package config

import (
	"os"
	"time"
)

// Config holds every tunable runtime parameter for the fast service.
type Config struct {
	// Addr is the TCP address the HTTP server listens on (host:port).
	Addr string
	// ReadTimeout bounds the time spent reading the full request.
	ReadTimeout time.Duration
	// WriteTimeout bounds the time spent writing the response.
	WriteTimeout time.Duration
	// IdleTimeout is the keep-alive idle timeout for connections.
	IdleTimeout time.Duration
	// ShutdownTimeout bounds graceful shutdown before the process is forced
	// to exit.
	ShutdownTimeout time.Duration
	// LogLevel is the minimum zerolog level ("debug", "info", "warn", ...).
	LogLevel string
}

// Load reads configuration from the environment, applying performance-oriented
// defaults. Every variable is prefixed with FAST_.
func Load() Config {
	return Config{
		Addr:            getString("FAST_ADDR", ":8080"),
		ReadTimeout:     getDuration("FAST_READ_TIMEOUT", 5*time.Second),
		WriteTimeout:    getDuration("FAST_WRITE_TIMEOUT", 10*time.Second),
		IdleTimeout:     getDuration("FAST_IDLE_TIMEOUT", 60*time.Second),
		ShutdownTimeout: getDuration("FAST_SHUTDOWN_TIMEOUT", 15*time.Second),
		LogLevel:        getString("FAST_LOG_LEVEL", "info"),
	}
}

func getString(key, def string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return def
}

func getDuration(key string, def time.Duration) time.Duration {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return def
}
