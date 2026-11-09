package auth

import (
	"context"
	"time"
)

type Principal struct {
	SessionID int64
	UserID    int64
	Role      string
	ExpiresAt time.Time
}

type principalKey struct{}

func WithPrincipal(ctx context.Context, principal Principal) context.Context {
	return context.WithValue(ctx, principalKey{}, principal)
}

func PrincipalFromContext(ctx context.Context) (Principal, bool) {
	principal, ok := ctx.Value(principalKey{}).(Principal)
	return principal, ok
}
