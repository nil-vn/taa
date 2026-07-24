package observability

import (
	"context"
	"errors"
	"time"

	"recruitment-automation/internal/platform/clock"
)

// DatabaseChecker is the only dependency required for API readiness.
type DatabaseChecker interface {
	Health(context.Context) error
}

type HealthResponse struct {
	Status  string    `json:"status"`
	Service string    `json:"service"`
	Time    time.Time `json:"time"`
}

type ReadinessResponse struct {
	Status string            `json:"status"`
	Checks map[string]string `json:"checks"`
	Time   time.Time         `json:"time"`
}

// HealthService supplies dependency-minimal liveness and readiness state.
type HealthService struct {
	service  string
	clock    clock.Clock
	database DatabaseChecker
}

func NewHealthService(
	service string,
	healthClock clock.Clock,
	database DatabaseChecker,
) (*HealthService, error) {
	if service == "" {
		return nil, errors.New("health service name is required")
	}
	if healthClock == nil {
		return nil, errors.New("health clock is required")
	}
	if database == nil {
		return nil, errors.New("health database checker is required")
	}
	return &HealthService{
		service:  service,
		clock:    healthClock,
		database: database,
	}, nil
}

// Liveness reports process availability without touching any dependency.
func (health *HealthService) Liveness() HealthResponse {
	return HealthResponse{
		Status:  "ok",
		Service: health.service,
		Time:    health.clock.Now().UTC(),
	}
}

// Readiness checks only the required local database dependency. External AI,
// SMTP, storage and malware providers are deliberately absent from this API.
func (health *HealthService) Readiness(ctx context.Context) (ReadinessResponse, error) {
	response := ReadinessResponse{
		Status: "ready",
		Checks: map[string]string{"database": "ok"},
		Time:   health.clock.Now().UTC(),
	}
	if err := health.database.Health(ctx); err != nil {
		response.Status = "not_ready"
		response.Checks["database"] = "failed"
		return response, err
	}
	return response, nil
}
