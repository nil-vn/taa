package integration_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"recruitment-automation/internal/platform/apperror"
	"recruitment-automation/internal/platform/httpx"
	"recruitment-automation/internal/platform/idgen"
	"recruitment-automation/internal/platform/observability"
	"recruitment-automation/tests/helpers/fakeid"
)

// NFR-HTTP-001
func TestHTTPMiddlewarePreservesValidRequestIDAndReplacesInvalidValue(t *testing.T) {
	router := newHTTPTestRouter(t, httpx.Options{
		IDGenerator: fakeid.New("00000000-0000-4000-8000-000000000001"),
	})
	router.Get("/request-id", func(response http.ResponseWriter, request *http.Request) {
		_, _ = response.Write([]byte(httpx.RequestID(request.Context())))
	})

	validRequest := httptest.NewRequest(http.MethodGet, "/request-id", nil)
	validRequest.Header.Set("X-Request-ID", "client-request-123")
	validResponse := httptest.NewRecorder()
	router.ServeHTTP(validResponse, validRequest)
	if got := validResponse.Header().Get("X-Request-ID"); got != "client-request-123" {
		t.Fatalf("valid response request ID = %q", got)
	}
	if got := validResponse.Body.String(); got != "client-request-123" {
		t.Fatalf("request context ID = %q", got)
	}

	invalidRequest := httptest.NewRequest(http.MethodGet, "/request-id", nil)
	invalidRequest.Header.Set("X-Request-ID", "bad")
	invalidResponse := httptest.NewRecorder()
	router.ServeHTTP(invalidResponse, invalidRequest)
	const generated = "00000000-0000-4000-8000-000000000001"
	if got := invalidResponse.Header().Get("X-Request-ID"); got != generated {
		t.Fatalf("replacement request ID = %q, want %q", got, generated)
	}
	if got := invalidResponse.Body.String(); got != generated {
		t.Fatalf("replacement context ID = %q, want %q", got, generated)
	}
}

// NFR-HTTP-002
func TestHTTPMiddlewareRecoversAndLogsWithoutLeakingPanicOrQuery(t *testing.T) {
	var logs bytes.Buffer
	router := newHTTPTestRouter(t, httpx.Options{
		Logger: slog.New(slog.NewJSONHandler(&logs, nil)),
	})
	router.Get("/panic", func(http.ResponseWriter, *http.Request) {
		panic("SELECT secret@example.invalid password=synthetic-secret")
	})

	request := httptest.NewRequest(http.MethodGet, "/panic?token=synthetic-token", nil)
	request.Header.Set("X-Request-ID", "panic-request-123")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	envelope := decodeErrorEnvelope(t, response)
	if response.Code != http.StatusInternalServerError || envelope.Code != "internal_error" {
		t.Fatalf("panic response = %d %+v", response.Code, envelope)
	}
	if envelope.RequestID != "panic-request-123" {
		t.Fatalf("panic request ID = %q", envelope.RequestID)
	}

	for _, sensitive := range []string{
		"SELECT",
		"secret@example.invalid",
		"synthetic-secret",
		"synthetic-token",
	} {
		if strings.Contains(response.Body.String(), sensitive) || strings.Contains(logs.String(), sensitive) {
			t.Fatalf("panic response or log leaked %q", sensitive)
		}
	}
	if !strings.Contains(logs.String(), `"status":500`) ||
		!strings.Contains(logs.String(), `"request_id":"panic-request-123"`) {
		t.Fatalf("structured access log missing status/request ID: %s", logs.String())
	}
}

// NFR-HTTP-008
func TestHTTPMiddlewareDiscardsWrittenSuccessResponseBeforeRecoveringPanic(t *testing.T) {
	var logs bytes.Buffer
	metrics := observability.NewRegistry(true)
	router := newHTTPTestRouter(t, httpx.Options{
		Logger:  slog.New(slog.NewJSONHandler(&logs, nil)),
		Metrics: metrics,
	})
	router.Get("/write-then-panic", func(response http.ResponseWriter, _ *http.Request) {
		response.Header().Set("X-Partial-Response", "sensitive-handler-header")
		response.Header().Set("Content-Type", "text/plain")
		response.WriteHeader(http.StatusOK)
		_, _ = response.Write([]byte("partial-sensitive-body"))
		panic("SELECT secret@example.invalid password=synthetic-secret")
	})

	request := httptest.NewRequest(
		http.MethodGet,
		"/write-then-panic?token=synthetic-token",
		nil,
	)
	request.Header.Set("X-Request-ID", "partial-panic-request-123")
	response := newHeaderCountingRecorder()
	router.ServeHTTP(response, request)

	if len(response.statuses) != 1 || response.statuses[0] != http.StatusInternalServerError {
		t.Fatalf("response statuses = %v, want exactly [500]", response.statuses)
	}
	if response.Header().Get("X-Partial-Response") != "" {
		t.Fatalf("panic response leaked handler header: %v", response.Header())
	}
	if got := response.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("panic content type = %q", got)
	}
	if strings.Contains(response.body.String(), "partial-sensitive-body") {
		t.Fatalf("panic response leaked partial body: %s", response.body.String())
	}

	decoder := json.NewDecoder(bytes.NewReader(response.body.Bytes()))
	var envelope httpx.ErrorEnvelope
	if err := decoder.Decode(&envelope); err != nil {
		t.Fatalf("decode panic envelope: %v; body=%s", err, response.body.String())
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		t.Fatalf("panic response contains more than one JSON value: %v; body=%s", err, response.body.String())
	}
	if envelope.Code != "internal_error" ||
		envelope.RequestID != "partial-panic-request-123" ||
		envelope.Details == nil {
		t.Fatalf("panic envelope = %+v", envelope)
	}
	if envelope.RequestID != response.Header().Get("X-Request-ID") {
		t.Fatalf(
			"envelope request ID %q != response header %q",
			envelope.RequestID,
			response.Header().Get("X-Request-ID"),
		)
	}

	for _, sensitive := range []string{
		"partial-sensitive-body",
		"sensitive-handler-header",
		"SELECT",
		"secret@example.invalid",
		"synthetic-secret",
		"synthetic-token",
	} {
		if strings.Contains(response.body.String(), sensitive) ||
			strings.Contains(logs.String(), sensitive) {
			t.Fatalf("panic response or log leaked %q", sensitive)
		}
	}
	if !strings.Contains(logs.String(), `"status":500`) ||
		!strings.Contains(logs.String(), `"request_id":"partial-panic-request-123"`) {
		t.Fatalf("structured access log missing final status/request ID: %s", logs.String())
	}
	snapshot := metrics.Snapshot()
	if snapshot.Counters[observability.MetricHTTPRequestsTotal] != 1 ||
		snapshot.Counters[observability.MetricHTTPErrorsTotal] != 1 {
		t.Fatalf("panic metrics = %+v", snapshot.Counters)
	}
}

// NFR-HTTP-003
func TestHTTPMiddlewareRejectsDeclaredAndStreamingBodiesOverLimit(t *testing.T) {
	var calls atomic.Int32
	router := newHTTPTestRouter(t, httpx.Options{BodyLimit: 8})
	router.Post("/body", httpx.Handle(func(_ http.ResponseWriter, request *http.Request) error {
		calls.Add(1)
		_, err := io.ReadAll(request.Body)
		return err
	}))

	declaredRequest := httptest.NewRequest(http.MethodPost, "/body", strings.NewReader("123456789"))
	declaredResponse := httptest.NewRecorder()
	router.ServeHTTP(declaredResponse, declaredRequest)
	if envelope := decodeErrorEnvelope(t, declaredResponse); declaredResponse.Code != http.StatusRequestEntityTooLarge ||
		envelope.Code != "payload_too_large" {
		t.Fatalf("declared body response = %d %+v", declaredResponse.Code, envelope)
	}
	if calls.Load() != 0 {
		t.Fatalf("handler calls after declared oversize body = %d, want 0", calls.Load())
	}

	streamingRequest := httptest.NewRequest(http.MethodPost, "/body", strings.NewReader("123456789"))
	streamingRequest.ContentLength = -1
	streamingResponse := httptest.NewRecorder()
	router.ServeHTTP(streamingResponse, streamingRequest)
	if envelope := decodeErrorEnvelope(t, streamingResponse); streamingResponse.Code != http.StatusRequestEntityTooLarge ||
		envelope.Code != "payload_too_large" {
		t.Fatalf("streaming body response = %d %+v", streamingResponse.Code, envelope)
	}
	if calls.Load() != 1 {
		t.Fatalf("handler calls after streaming oversize body = %d, want 1", calls.Load())
	}
}

// NFR-HTTP-004
func TestHTTPMiddlewareAppliesExactOriginCORSAllowlist(t *testing.T) {
	router := newHTTPTestRouter(t, httpx.Options{
		AllowedOrigins: []string{"https://app.example.invalid"},
	})
	router.Get("/cors", func(response http.ResponseWriter, _ *http.Request) {
		response.WriteHeader(http.StatusNoContent)
	})
	router.Options("/cors", func(response http.ResponseWriter, _ *http.Request) {
		response.WriteHeader(http.StatusNoContent)
	})

	preflight := httptest.NewRequest(http.MethodOptions, "/cors", nil)
	preflight.Header.Set("Origin", "https://app.example.invalid")
	preflight.Header.Set("Access-Control-Request-Method", http.MethodPost)
	preflightResponse := httptest.NewRecorder()
	router.ServeHTTP(preflightResponse, preflight)
	if preflightResponse.Code != http.StatusNoContent {
		t.Fatalf("preflight status = %d", preflightResponse.Code)
	}
	if got := preflightResponse.Header().Get("Access-Control-Allow-Origin"); got != "https://app.example.invalid" {
		t.Fatalf("allow origin = %q", got)
	}
	if got := preflightResponse.Header().Get("Access-Control-Allow-Credentials"); got != "true" {
		t.Fatalf("allow credentials = %q", got)
	}

	disallowed := httptest.NewRequest(http.MethodGet, "/cors", nil)
	disallowed.Header.Set("Origin", "https://attacker.example.invalid")
	disallowedResponse := httptest.NewRecorder()
	router.ServeHTTP(disallowedResponse, disallowed)
	if envelope := decodeErrorEnvelope(t, disallowedResponse); disallowedResponse.Code != http.StatusForbidden ||
		envelope.Code != string(apperror.CodeForbidden) {
		t.Fatalf("disallowed origin response = %d %+v", disallowedResponse.Code, envelope)
	}
	if got := disallowedResponse.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("disallowed response allow origin = %q", got)
	}
}

// NFR-HTTP-005
func TestHTTPMiddlewareSetsProductionSecurityHeaders(t *testing.T) {
	router := newHTTPTestRouter(t, httpx.Options{Production: true})
	router.Get("/headers", func(response http.ResponseWriter, _ *http.Request) {
		response.WriteHeader(http.StatusNoContent)
	})

	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/headers", nil))
	expected := map[string]string{
		"Cache-Control":             "no-store",
		"Content-Security-Policy":   "default-src 'none'; frame-ancestors 'none'",
		"Permissions-Policy":        "camera=(), geolocation=(), microphone=()",
		"Referrer-Policy":           "no-referrer",
		"Strict-Transport-Security": "max-age=31536000; includeSubDomains",
		"X-Content-Type-Options":    "nosniff",
		"X-Frame-Options":           "DENY",
	}
	for header, want := range expected {
		if got := response.Header().Get(header); got != want {
			t.Errorf("%s = %q, want %q", header, got, want)
		}
	}
}

// NFR-HTTP-006
func TestHTTPMiddlewareReturnsRedactedEnvelopeOnTimeout(t *testing.T) {
	release := make(chan struct{})
	router := newHTTPTestRouter(t, httpx.Options{RequestTimeout: 5 * time.Millisecond})
	router.Get("/timeout", func(_ http.ResponseWriter, request *http.Request) {
		<-request.Context().Done()
		<-release
	})

	request := httptest.NewRequest(http.MethodGet, "/timeout", nil)
	request.Header.Set("X-Request-ID", "timeout-request-123")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	close(release)

	envelope := decodeErrorEnvelope(t, response)
	if response.Code != http.StatusServiceUnavailable ||
		envelope.Code != string(apperror.CodeServiceUnavailable) ||
		envelope.RequestID != "timeout-request-123" {
		t.Fatalf("timeout response = %d %+v", response.Code, envelope)
	}
}

// NFR-HTTP-007
func TestHTTPErrorMapperMapsKnownFailuresAndRedactsUnknownErrors(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantCode   string
	}{
		{
			name: "validation",
			err: apperror.New(
				apperror.CodeValidationFailed,
				apperror.Detail{Field: "name", Code: "required", Message: "Name is required."},
			),
			wantStatus: http.StatusUnprocessableEntity,
			wantCode:   string(apperror.CodeValidationFailed),
		},
		{
			name:       "version conflict",
			err:        apperror.New(apperror.CodeVersionConflict),
			wantStatus: http.StatusConflict,
			wantCode:   string(apperror.CodeVersionConflict),
		},
		{
			name:       "out of scope",
			err:        apperror.New(apperror.CodeResourceNotFound),
			wantStatus: http.StatusNotFound,
			wantCode:   string(apperror.CodeResourceNotFound),
		},
		{
			name:       "unknown",
			err:        errors.New("SQL SELECT password=synthetic-secret"),
			wantStatus: http.StatusInternalServerError,
			wantCode:   "internal_error",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			router := newHTTPTestRouter(t, httpx.Options{})
			router.Get("/error", httpx.Handle(func(http.ResponseWriter, *http.Request) error {
				return test.err
			}))

			request := httptest.NewRequest(http.MethodGet, "/error", nil)
			request.Header.Set("X-Request-ID", "mapper-request-123")
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)

			envelope := decodeErrorEnvelope(t, response)
			if response.Code != test.wantStatus || envelope.Code != test.wantCode {
				t.Fatalf("mapped response = %d %+v", response.Code, envelope)
			}
			if envelope.RequestID != "mapper-request-123" {
				t.Fatalf("mapped request ID = %q", envelope.RequestID)
			}
			if strings.Contains(response.Body.String(), "SQL") ||
				strings.Contains(response.Body.String(), "synthetic-secret") {
				t.Fatalf("mapped response leaked internal error: %s", response.Body.String())
			}
		})
	}
}

func newHTTPTestRouter(t *testing.T, overrides httpx.Options) chi.Router {
	t.Helper()

	options := httpx.Options{
		IDGenerator:    idgen.NewUUIDGenerator(),
		Logger:         slog.New(slog.NewTextHandler(io.Discard, nil)),
		BodyLimit:      1 << 20,
		RequestTimeout: time.Second,
	}
	if overrides.IDGenerator != nil {
		options.IDGenerator = overrides.IDGenerator
	}
	if overrides.Logger != nil {
		options.Logger = overrides.Logger
	}
	if overrides.BodyLimit != 0 {
		options.BodyLimit = overrides.BodyLimit
	}
	if overrides.AllowedOrigins != nil {
		options.AllowedOrigins = overrides.AllowedOrigins
	}
	if overrides.RequestTimeout != 0 {
		options.RequestTimeout = overrides.RequestTimeout
	}
	options.Production = overrides.Production
	options.Metrics = overrides.Metrics

	router, err := httpx.NewRouter(options)
	if err != nil {
		t.Fatalf("create HTTP test router: %v", err)
	}
	return router
}

func decodeErrorEnvelope(t *testing.T, response *httptest.ResponseRecorder) httpx.ErrorEnvelope {
	t.Helper()

	var envelope httpx.ErrorEnvelope
	if err := json.Unmarshal(response.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode error envelope %q: %v", response.Body.String(), err)
	}
	if envelope.Details == nil {
		t.Fatal("error envelope details must be an array")
	}
	if envelope.RequestID != response.Header().Get("X-Request-ID") {
		t.Fatalf(
			"envelope request ID %q != response header %q",
			envelope.RequestID,
			response.Header().Get("X-Request-ID"),
		)
	}
	return envelope
}

type headerCountingRecorder struct {
	header   http.Header
	body     bytes.Buffer
	statuses []int
}

func newHeaderCountingRecorder() *headerCountingRecorder {
	return &headerCountingRecorder{header: make(http.Header)}
}

func (recorder *headerCountingRecorder) Header() http.Header {
	return recorder.header
}

func (recorder *headerCountingRecorder) WriteHeader(status int) {
	recorder.statuses = append(recorder.statuses, status)
}

func (recorder *headerCountingRecorder) Write(body []byte) (int, error) {
	if len(recorder.statuses) == 0 {
		recorder.WriteHeader(http.StatusOK)
	}
	return recorder.body.Write(body)
}
