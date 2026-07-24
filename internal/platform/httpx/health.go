package httpx

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"recruitment-automation/internal/platform/apperror"
	"recruitment-automation/internal/platform/observability"
)

// RegisterHealthRoutes adds the public liveness and readiness contract to an
// API router mounted at /api/v1.
func RegisterHealthRoutes(router chi.Router, health *observability.HealthService) error {
	if router == nil {
		return errors.New("health router is required")
	}
	if health == nil {
		return errors.New("health service is required")
	}

	router.Get("/health/live", func(response http.ResponseWriter, _ *http.Request) {
		writeJSON(response, http.StatusOK, health.Liveness())
	})
	router.Get("/health/ready", Handle(func(response http.ResponseWriter, request *http.Request) error {
		readiness, err := health.Readiness(request.Context())
		if err != nil {
			return apperror.Wrap(err, apperror.CodeServiceUnavailable)
		}
		writeJSON(response, http.StatusOK, readiness)
		return nil
	}))
	return nil
}
