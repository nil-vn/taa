package httpx

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"regexp"
	"sync"

	"recruitment-automation/internal/platform/auth"
	"recruitment-automation/internal/platform/idgen"
)

type requestIDContextKey struct{}
type accessLogContextKey struct{}

type accessLogContext struct {
	mu             sync.RWMutex
	actorID        string
	maskedTenantID string
}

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
			ctx = context.WithValue(ctx, accessLogContextKey{}, &accessLogContext{})
			next.ServeHTTP(response, request.WithContext(ctx))
		})
	}
}

func setAccessLogActor(ctx context.Context, actor auth.ActorContext) {
	metadata, _ := ctx.Value(accessLogContextKey{}).(*accessLogContext)
	if metadata == nil || !actor.Valid() {
		return
	}
	metadata.mu.Lock()
	defer metadata.mu.Unlock()
	metadata.actorID = actor.ActorID()
	metadata.maskedTenantID = maskTenantID(actor.TenantID())
}

func accessLogActor(ctx context.Context) (string, string) {
	metadata, _ := ctx.Value(accessLogContextKey{}).(*accessLogContext)
	if metadata == nil {
		return "", ""
	}
	metadata.mu.RLock()
	defer metadata.mu.RUnlock()
	return metadata.actorID, metadata.maskedTenantID
}

func maskTenantID(tenantID string) string {
	digest := sha256.Sum256([]byte(tenantID))
	return "sha256:" + hex.EncodeToString(digest[:6])
}
