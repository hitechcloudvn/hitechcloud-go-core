package hitechcloud

import (
	"context"
	"net/http"
)

type clientKey[C any] struct{}

// WithClient stores a client (typically a product SDK client) in ctx.
func WithClient[C any](ctx context.Context, client C) context.Context {
	return context.WithValue(ctx, clientKey[C]{}, client)
}

// ClientFrom returns the client of type C stored with WithClient.
func ClientFrom[C any](ctx context.Context) (C, bool) {
	c, ok := ctx.Value(clientKey[C]{}).(C)
	return c, ok
}

// MustClientFrom is ClientFrom that panics when no client was stored (a wiring error).
func MustClientFrom[C any](ctx context.Context) C {
	c, ok := ClientFrom[C](ctx)
	if !ok {
		panic("hitechcloud: client is not registered in the request context")
	}
	return c
}

// ClientMiddleware injects client into every request context.
func ClientMiddleware[C any](client C) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			next.ServeHTTP(w, r.WithContext(WithClient(r.Context(), client)))
		})
	}
}
