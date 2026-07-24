package httpx

import (
	"context"
	"net/http"
	"regexp"

	"recruitment-automation/internal/platform/idgen"
)

type requestIDContextKey struct{}

var requestIDPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._:-]{7,127}$`)

// RequestID returns the validated correlation ID stored on a request.
func RequestID(ctx context.Context) string {
	requestID, _ := ctx.Value(requestIDContextKey{}).(string)
	return requestID
}

func requestIDMiddleware(generator idgen.IDGenerator) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
			requestID := request.Header.Get("X-Request-ID")
			if !requestIDPattern.MatchString(requestID) {
				generated, err := generator.NewID()
				if err != nil {
					requestID = "request-id-generation-failed"
				} else {
					requestID = generated
				}
			}

			response.Header().Set("X-Request-ID", requestID)
			ctx := context.WithValue(request.Context(), requestIDContextKey{}, requestID)
			next.ServeHTTP(response, request.WithContext(ctx))
		})
	}
}
