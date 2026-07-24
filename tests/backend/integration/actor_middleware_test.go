package integration_test

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"recruitment-automation/internal/platform/apperror"
	"recruitment-automation/internal/platform/auth"
	"recruitment-automation/internal/platform/httpx"
)

// NFR-AUTHZ-003
func TestProtectedHTTPHandlerResolvesActorBeforeServiceCall(t *testing.T) {
	actor, err := auth.NewStaffContext("user-001", "tenant-001", auth.RoleAdmin, nil)
	if err != nil {
		t.Fatalf("create actor: %v", err)
	}
	var resolverCalls atomic.Int32
	var serviceCalls atomic.Int32
	middleware, err := httpx.ResolveActor(auth.ResolverFunc(
		func(context.Context, *http.Request) (auth.ActorContext, error) {
			resolverCalls.Add(1)
			return actor, nil
		},
	))
	if err != nil {
		t.Fatalf("create actor middleware: %v", err)
	}

	router := newHTTPTestRouter(t, httpx.Options{})
	router.With(middleware).Get("/protected", httpx.Handle(
		func(response http.ResponseWriter, request *http.Request) error {
			resolved, err := auth.RequireActor(request.Context())
			if err != nil {
				return err
			}
			serviceCalls.Add(1)
			_, _ = response.Write([]byte(resolved.TenantID()))
			return nil
		},
	))

	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/protected", nil))
	if response.Code != http.StatusOK || response.Body.String() != "tenant-001" {
		t.Fatalf("protected response = %d %q", response.Code, response.Body.String())
	}
	if resolverCalls.Load() != 1 || serviceCalls.Load() != 1 {
		t.Fatalf("resolver calls = %d, service calls = %d", resolverCalls.Load(), serviceCalls.Load())
	}
}

// SEC-AUTHN-001
func TestSEC_AUTHN_001_ProtectedHTTPHandlerDoesNotCallServiceWhenActorResolutionFails(t *testing.T) {
	var serviceCalls atomic.Int32
	middleware, err := httpx.ResolveActor(auth.ResolverFunc(
		func(context.Context, *http.Request) (auth.ActorContext, error) {
			return auth.ActorContext{}, apperror.New(apperror.CodeAuthenticationRequired)
		},
	))
	if err != nil {
		t.Fatalf("create actor middleware: %v", err)
	}

	router := newHTTPTestRouter(t, httpx.Options{})
	router.With(middleware).Get("/protected", func(response http.ResponseWriter, _ *http.Request) {
		serviceCalls.Add(1)
		response.WriteHeader(http.StatusNoContent)
	})

	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/protected", nil)
	request.Header.Set("X-Request-ID", "authn-request-123")
	router.ServeHTTP(response, request)
	envelope := decodeErrorEnvelope(t, response)
	if response.Code != http.StatusUnauthorized ||
		envelope.Code != string(apperror.CodeAuthenticationRequired) ||
		envelope.RequestID != "authn-request-123" {
		t.Fatalf("resolution failure response = %d %+v", response.Code, envelope)
	}
	if serviceCalls.Load() != 0 {
		t.Fatalf("service calls = %d, want 0", serviceCalls.Load())
	}
}

// SEC-AUTHN-002
func TestSEC_AUTHN_002_ProtectedHTTPHandlerRejectsInvalidResolvedContext(t *testing.T) {
	var serviceCalls atomic.Int32
	middleware, err := httpx.ResolveActor(auth.ResolverFunc(
		func(context.Context, *http.Request) (auth.ActorContext, error) {
			return auth.ActorContext{}, nil
		},
	))
	if err != nil {
		t.Fatalf("create actor middleware: %v", err)
	}

	router := newHTTPTestRouter(t, httpx.Options{})
	router.With(middleware).Get("/protected", func(http.ResponseWriter, *http.Request) {
		serviceCalls.Add(1)
	})

	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/protected", nil))
	envelope := decodeErrorEnvelope(t, response)
	if response.Code != http.StatusUnauthorized ||
		envelope.Code != string(apperror.CodeAuthenticationRequired) {
		t.Fatalf("invalid context response = %d %+v", response.Code, envelope)
	}
	if serviceCalls.Load() != 0 {
		t.Fatalf("service calls = %d, want 0", serviceCalls.Load())
	}
}

func TestResolveActorRequiresResolver(t *testing.T) {
	if _, err := httpx.ResolveActor(nil); err == nil {
		t.Fatal("nil resolver must be rejected")
	}
}

// NFR-OBSERVABILITY-005
func TestProtectedHTTPAccessLogIncludesActorAndOnlyMaskedTenant(t *testing.T) {
	actor, err := auth.NewStaffContext("user-001", "tenant-sensitive-001", auth.RoleAdmin, nil)
	if err != nil {
		t.Fatalf("create actor: %v", err)
	}
	middleware, err := httpx.ResolveActor(auth.ResolverFunc(
		func(context.Context, *http.Request) (auth.ActorContext, error) {
			return actor, nil
		},
	))
	if err != nil {
		t.Fatalf("create actor middleware: %v", err)
	}
	var logs bytes.Buffer
	router := newHTTPTestRouter(t, httpx.Options{
		Logger: slog.New(slog.NewJSONHandler(&logs, nil)),
	})
	router.With(middleware).Get("/protected-log", func(response http.ResponseWriter, _ *http.Request) {
		response.WriteHeader(http.StatusNoContent)
	})

	router.ServeHTTP(
		httptest.NewRecorder(),
		httptest.NewRequest(http.MethodGet, "/protected-log", nil),
	)
	if !strings.Contains(logs.String(), `"actor_id":"user-001"`) ||
		!strings.Contains(logs.String(), `"tenant_id":"sha256:`) {
		t.Fatalf("protected access log missing actor/masked tenant: %s", logs.String())
	}
	if strings.Contains(logs.String(), "tenant-sensitive-001") {
		t.Fatalf("protected access log leaked raw tenant ID: %s", logs.String())
	}
}
