package httpx

import (
	"errors"
	"net/http"

	"recruitment-automation/internal/platform/auth"
)

// ResolveActor returns middleware that authenticates and resolves the actor
// before any protected handler or service is invoked.
func ResolveActor(resolver auth.Resolver) (func(http.Handler) http.Handler, error) {
	if resolver == nil {
		return nil, errors.New("actor resolver is required")
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
			actor, err := resolver.Resolve(request.Context(), request)
			if err != nil {
				WriteError(response, request, err)
				return
			}

			ctx, err := auth.WithActor(request.Context(), actor)
			if err != nil {
				WriteError(response, request, err)
				return
			}
			setAccessLogActor(request.Context(), actor)
			next.ServeHTTP(response, request.WithContext(ctx))
		})
	}, nil
}
