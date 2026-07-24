package integration_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"recruitment-automation/db/migrations"
	"recruitment-automation/internal/platform/apperror"
	platformdatabase "recruitment-automation/internal/platform/database"
	"recruitment-automation/internal/platform/httpx"
	"recruitment-automation/internal/platform/observability"
	"recruitment-automation/tests/helpers/fakeclock"
)

type countingDatabaseChecker struct {
	calls atomic.Int32
	err   error
}

func (checker *countingDatabaseChecker) Health(context.Context) error {
	checker.calls.Add(1)
	return checker.err
}

// NFR-HEALTH-001
func TestLivenessMatchesOpenAPIWithoutCheckingAnyDependency(t *testing.T) {
	checker := &countingDatabaseChecker{err: errors.New("database should not be called")}
	router := newHealthTestRouter(t, checker)

	request := httptest.NewRequest(http.MethodGet, "/api/v1/health/live", nil)
	request.Header.Set("X-Request-ID", "health-live-request")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("liveness status = %d, body=%s", response.Code, response.Body.String())
	}
	var body struct {
		Status  string    `json:"status"`
		Service string    `json:"service"`
		Time    time.Time `json:"time"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode liveness response: %v", err)
	}
	if body.Status != "ok" ||
		body.Service != "api" ||
		!body.Time.Equal(time.Date(2026, time.July, 24, 1, 2, 3, 0, time.UTC)) {
		t.Fatalf("liveness body = %+v", body)
	}
	if checker.calls.Load() != 0 {
		t.Fatalf("liveness database calls = %d, want 0", checker.calls.Load())
	}
	if response.Header().Get("X-Request-ID") != "health-live-request" {
		t.Fatalf("liveness request ID = %q", response.Header().Get("X-Request-ID"))
	}
}

// NFR-HEALTH-002
func TestReadinessChecksOnlyDatabaseAndReturnsContractResponse(t *testing.T) {
	checker := &countingDatabaseChecker{}
	router := newHealthTestRouter(t, checker)

	response := httptest.NewRecorder()
	router.ServeHTTP(
		response,
		httptest.NewRequest(http.MethodGet, "/api/v1/health/ready", nil),
	)
	if response.Code != http.StatusOK {
		t.Fatalf("readiness status = %d, body=%s", response.Code, response.Body.String())
	}
	var body observability.ReadinessResponse
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode readiness response: %v", err)
	}
	if body.Status != "ready" ||
		body.Checks["database"] != "ok" ||
		len(body.Checks) != 1 {
		t.Fatalf("readiness body = %+v", body)
	}
	if checker.calls.Load() != 1 {
		t.Fatalf("readiness database calls = %d, want 1", checker.calls.Load())
	}
}

// NFR-HEALTH-003
func TestReadinessDatabaseFailureReturnsRedactedServiceUnavailable(t *testing.T) {
	checker := &countingDatabaseChecker{
		err: errors.New("SELECT smtp_password, ai_api_key FROM synthetic_secret"),
	}
	router := newHealthTestRouter(t, checker)

	request := httptest.NewRequest(http.MethodGet, "/api/v1/health/ready", nil)
	request.Header.Set("X-Request-ID", "health-ready-failed")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	envelope := decodeErrorEnvelope(t, response)
	if response.Code != http.StatusServiceUnavailable ||
		envelope.Code != string(apperror.CodeServiceUnavailable) ||
		envelope.RequestID != "health-ready-failed" {
		t.Fatalf("failed readiness response = %d %+v", response.Code, envelope)
	}
	for _, sensitive := range []string{"SELECT", "smtp_password", "ai_api_key", "synthetic_secret"} {
		if bytes.Contains(response.Body.Bytes(), []byte(sensitive)) {
			t.Fatalf("readiness response leaked %q: %s", sensitive, response.Body.String())
		}
	}
	if checker.calls.Load() != 1 {
		t.Fatalf("failed readiness database calls = %d, want 1", checker.calls.Load())
	}
}

// NFR-HEALTH-004
func TestReadinessRejectsUnmigratedAndBrokenSchemaAndAcceptsCurrentSchema(t *testing.T) {
	runtime := openDatabaseRuntime(t, "schema-readiness.db", platformdatabase.DefaultBusyTimeout)
	checker, err := platformdatabase.NewSchemaReadinessChecker(runtime, migrations.Files)
	if err != nil {
		t.Fatalf("create schema readiness checker: %v", err)
	}
	router := newHealthTestRouter(t, checker)

	assertReadinessStatus(t, router, http.StatusServiceUnavailable, "not_ready")

	migrator, err := platformdatabase.NewMigrator(runtime.SQLDB(), migrations.Files)
	if err != nil {
		t.Fatalf("create migrator: %v", err)
	}
	if _, err := migrator.Up(context.Background()); err != nil {
		t.Fatalf("migrate readiness database: %v", err)
	}
	assertReadinessStatus(t, router, http.StatusOK, "ready")

	if _, err := runtime.SQLDB().ExecContext(
		context.Background(),
		`INSERT INTO schema_versions (version_id, is_applied) VALUES (99999, 1)`,
	); err != nil {
		t.Fatalf("add ahead schema version: %v", err)
	}
	assertReadinessStatus(t, router, http.StatusServiceUnavailable, "not_ready")
	if _, err := runtime.SQLDB().ExecContext(
		context.Background(),
		`DELETE FROM schema_versions WHERE version_id = 99999`,
	); err != nil {
		t.Fatalf("remove ahead schema version: %v", err)
	}

	if _, err := runtime.SQLDB().ExecContext(
		context.Background(),
		`DROP TABLE schema_versions;
		 CREATE TABLE schema_versions (broken_column TEXT NOT NULL)`,
	); err != nil {
		t.Fatalf("break schema migration history: %v", err)
	}
	assertReadinessStatus(t, router, http.StatusServiceUnavailable, "not_ready")
}

// NFR-OBSERVABILITY-004
func TestHTTPMiddlewareRecordsRequestErrorAndLatencyMetrics(t *testing.T) {
	registry := observability.NewRegistry(true)
	router := newHTTPTestRouter(t, httpx.Options{Metrics: registry})
	router.Get("/ok", func(response http.ResponseWriter, _ *http.Request) {
		response.WriteHeader(http.StatusNoContent)
	})
	router.Get("/failed", httpx.Handle(func(http.ResponseWriter, *http.Request) error {
		return errors.New("synthetic failure")
	}))

	router.ServeHTTP(
		httptest.NewRecorder(),
		httptest.NewRequest(http.MethodGet, "/ok", nil),
	)
	router.ServeHTTP(
		httptest.NewRecorder(),
		httptest.NewRequest(http.MethodGet, "/failed", nil),
	)

	snapshot := registry.Snapshot()
	if snapshot.Counters[observability.MetricHTTPRequestsTotal] != 2 {
		t.Fatalf("HTTP request counter = %d, want 2", snapshot.Counters[observability.MetricHTTPRequestsTotal])
	}
	if snapshot.Counters[observability.MetricHTTPErrorsTotal] != 1 {
		t.Fatalf("HTTP error counter = %d, want 1", snapshot.Counters[observability.MetricHTTPErrorsTotal])
	}
	duration := snapshot.Durations[observability.MetricHTTPRequestDuration]
	if duration.Count != 2 || duration.Total < 0 || duration.Max < 0 {
		t.Fatalf("HTTP duration metric = %+v", duration)
	}
}

func newHealthTestRouter(
	t *testing.T,
	checker observability.DatabaseChecker,
) chi.Router {
	t.Helper()
	health, err := observability.NewHealthService(
		"api",
		fakeclock.New(time.Date(2026, time.July, 24, 1, 2, 3, 0, time.UTC)),
		checker,
	)
	if err != nil {
		t.Fatalf("create health service: %v", err)
	}
	router := newHTTPTestRouter(t, httpx.Options{})
	router.Route("/api/v1", func(api chi.Router) {
		if err := httpx.RegisterHealthRoutes(api, health); err != nil {
			t.Fatalf("register health routes: %v", err)
		}
	})
	return router
}

func assertReadinessStatus(t *testing.T, router chi.Router, wantCode int, wantStatus string) {
	t.Helper()
	response := httptest.NewRecorder()
	router.ServeHTTP(
		response,
		httptest.NewRequest(http.MethodGet, "/api/v1/health/ready", nil),
	)
	if response.Code != wantCode {
		t.Fatalf(
			"readiness status code = %d, want %d; body=%s",
			response.Code,
			wantCode,
			response.Body.String(),
		)
	}
	if wantCode == http.StatusOK {
		var body observability.ReadinessResponse
		if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
			t.Fatalf("decode readiness response: %v", err)
		}
		if body.Status != wantStatus || body.Checks["database"] != "ok" {
			t.Fatalf("readiness body = %+v, want status %q", body, wantStatus)
		}
		return
	}
	envelope := decodeErrorEnvelope(t, response)
	if envelope.Code != string(apperror.CodeServiceUnavailable) {
		t.Fatalf("readiness envelope = %+v", envelope)
	}
}
