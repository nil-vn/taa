package httpx

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"slices"
	"time"

	"recruitment-automation/internal/platform/apperror"
	"recruitment-automation/internal/platform/observability"
)

func accessLogMiddleware(
	logger *slog.Logger,
	metrics *observability.Registry,
) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
			startedAt := time.Now()
			recorder := &responseRecorder{ResponseWriter: response}
			next.ServeHTTP(recorder, request)
			duration := time.Since(startedAt)
			recordHTTPMetrics(metrics, recorder.statusCode(), duration)
			attributes := []any{
				"request_id", RequestID(request.Context()),
				"method", request.Method,
				"path", request.URL.Path,
				"status", recorder.statusCode(),
				"response_bytes", recorder.bytes,
				"duration_ms", duration.Milliseconds(),
			}
			if actorID, tenantID := accessLogActor(request.Context()); actorID != "" {
				attributes = append(
					attributes,
					"actor_id", actorID,
					"tenant_id", tenantID,
				)
			}
			logger.Info("HTTP request completed", attributes...)
		})
	}
}

func recordHTTPMetrics(
	metrics *observability.Registry,
	status int,
	duration time.Duration,
) {
	if metrics == nil {
		return
	}
	_ = metrics.IncrementCounter(observability.MetricHTTPRequestsTotal)
	if status >= http.StatusBadRequest {
		_ = metrics.IncrementCounter(observability.MetricHTTPErrorsTotal)
	}
	_ = metrics.ObserveDuration(observability.MetricHTTPRequestDuration, duration)
}

func recoveryMiddleware(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
			buffer := newBufferedResponseWriter(response)
			defer func() {
				if recover() != nil {
					logger.Error("HTTP panic recovered", "request_id", RequestID(request.Context()))
					WriteError(response, request, errors.New("internal HTTP failure"))
					return
				}
				buffer.commit(response)
			}()
			next.ServeHTTP(buffer, request)
		})
	}
}

func bodyLimitMiddleware(limit int64) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
			if request.ContentLength > limit {
				WriteError(response, request, &http.MaxBytesError{Limit: limit})
				return
			}
			request.Body = http.MaxBytesReader(response, request.Body, limit)
			next.ServeHTTP(response, request)
		})
	}
}

func timeoutMiddleware(timeout time.Duration) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
			_, envelope := errorResponse(
				request.Context(),
				apperror.New(apperror.CodeServiceUnavailable),
			)
			body, _ := json.Marshal(envelope)
			response.Header().Set("Content-Type", "application/json")
			http.TimeoutHandler(next, timeout, string(body)+"\n").ServeHTTP(response, request)
		})
	}
}

func securityHeadersMiddleware(production bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
			headers := response.Header()
			headers.Set("Cache-Control", "no-store")
			headers.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
			headers.Set("Permissions-Policy", "camera=(), geolocation=(), microphone=()")
			headers.Set("Referrer-Policy", "no-referrer")
			headers.Set("X-Content-Type-Options", "nosniff")
			headers.Set("X-Frame-Options", "DENY")
			if production {
				headers.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
			}
			next.ServeHTTP(response, request)
		})
	}
}

func corsMiddleware(allowedOrigins []string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
			origin := request.Header.Get("Origin")
			if origin == "" {
				next.ServeHTTP(response, request)
				return
			}

			response.Header().Add("Vary", "Origin")
			if !slices.Contains(allowedOrigins, origin) {
				WriteError(response, request, apperror.New(apperror.CodeForbidden))
				return
			}

			headers := response.Header()
			headers.Set("Access-Control-Allow-Credentials", "true")
			headers.Set("Access-Control-Allow-Origin", origin)
			headers.Set("Access-Control-Expose-Headers", "ETag, Location, X-Request-ID")
			if request.Method == http.MethodOptions {
				headers.Add("Vary", "Access-Control-Request-Headers")
				headers.Add("Vary", "Access-Control-Request-Method")
				headers.Set(
					"Access-Control-Allow-Headers",
					"Authorization, Content-Type, Idempotency-Key, X-CSRF-Token, X-Request-ID",
				)
				headers.Set("Access-Control-Allow-Methods", "DELETE, GET, OPTIONS, PATCH, POST, PUT")
				response.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(response, request)
		})
	}
}

func validatedOrigins(origins []string) ([]string, error) {
	validated := make([]string, 0, len(origins))
	for _, origin := range origins {
		parsed, err := url.ParseRequestURI(origin)
		if err != nil ||
			(parsed.Scheme != "http" && parsed.Scheme != "https") ||
			parsed.Host == "" ||
			parsed.User != nil ||
			parsed.Path != "" ||
			parsed.RawQuery != "" ||
			parsed.Fragment != "" {
			return nil, fmt.Errorf("invalid CORS allowed origin")
		}
		if slices.Contains(validated, origin) {
			continue
		}
		validated = append(validated, origin)
	}
	return validated, nil
}
