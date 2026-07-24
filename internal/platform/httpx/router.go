// Package httpx owns shared HTTP transport primitives.
package httpx

import (
	"errors"
	"log/slog"
	"time"

	"github.com/go-chi/chi/v5"

	"recruitment-automation/internal/platform/idgen"
	"recruitment-automation/internal/platform/observability"
)

// Options configures the cross-cutting middleware applied to the root router.
type Options struct {
	IDGenerator    idgen.IDGenerator
	Logger         *slog.Logger
	BodyLimit      int64
	AllowedOrigins []string
	RequestTimeout time.Duration
	Production     bool
	Metrics        *observability.Registry
}

// NewRouter returns the root router with the platform middleware baseline.
func NewRouter(options Options) (chi.Router, error) {
	if options.IDGenerator == nil {
		return nil, errors.New("HTTP request ID generator is required")
	}
	if options.Logger == nil {
		return nil, errors.New("HTTP logger is required")
	}
	if options.BodyLimit < 1 {
		return nil, errors.New("HTTP body limit must be positive")
	}
	if options.RequestTimeout <= 0 {
		return nil, errors.New("HTTP request timeout must be positive")
	}

	allowedOrigins, err := validatedOrigins(options.AllowedOrigins)
	if err != nil {
		return nil, err
	}

	router := chi.NewRouter()
	router.Use(
		requestIDMiddleware(options.IDGenerator),
		accessLogMiddleware(options.Logger, options.Metrics),
		securityHeadersMiddleware(options.Production),
		corsMiddleware(allowedOrigins),
		timeoutMiddleware(options.RequestTimeout),
		recoveryMiddleware(options.Logger),
		bodyLimitMiddleware(options.BodyLimit),
	)
	return router, nil
}
