package auth

import (
	"context"
	"net/http"
)

// Resolver authenticates a request and resolves its current tenant scope.
type Resolver interface {
	Resolve(context.Context, *http.Request) (ActorContext, error)
}

// ResolverFunc adapts a function into a Resolver.
type ResolverFunc func(context.Context, *http.Request) (ActorContext, error)

func (resolve ResolverFunc) Resolve(ctx context.Context, request *http.Request) (ActorContext, error) {
	return resolve(ctx, request)
}
