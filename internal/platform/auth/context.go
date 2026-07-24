package auth

import (
	"context"

	"recruitment-automation/internal/platform/apperror"
)

type actorContextKey struct{}

// WithActor returns a child context carrying a validated, server-resolved actor.
func WithActor(ctx context.Context, actor ActorContext) (context.Context, error) {
	if !actor.Valid() {
		return ctx, apperror.New(apperror.CodeAuthenticationRequired)
	}
	return context.WithValue(ctx, actorContextKey{}, actor), nil
}

// ActorFromContext retrieves the actor resolved before the handler was invoked.
func ActorFromContext(ctx context.Context) (ActorContext, bool) {
	actor, ok := ctx.Value(actorContextKey{}).(ActorContext)
	return actor, ok && actor.Valid()
}

// RequireActor retrieves the actor or returns the canonical unauthenticated failure.
func RequireActor(ctx context.Context) (ActorContext, error) {
	actor, ok := ActorFromContext(ctx)
	if !ok {
		return ActorContext{}, apperror.New(apperror.CodeAuthenticationRequired)
	}
	return actor, nil
}
