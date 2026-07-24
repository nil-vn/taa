// Package httpx owns shared HTTP transport primitives.
package httpx

import "github.com/go-chi/chi/v5"

// NewRouter returns the root router without domain routes or middleware.
// Middleware and lifecycle configuration are introduced by WP-02.
func NewRouter() chi.Router {
	return chi.NewRouter()
}
