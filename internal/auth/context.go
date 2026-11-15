package auth

import (
	"c4015/internal/domain/users"
	"context"
)

type userKey struct{}

func WithUser(ctx context.Context, user users.User) context.Context {
	return context.WithValue(ctx, userKey{}, user)
}

func CurrentUser(ctx context.Context) users.User {
	u, _ := ctx.Value(userKey{}).(users.User)
	return u
}

func IsOwner(ctx context.Context, userID string) bool {
	return userID != "" && CurrentUser(ctx).ID == userID
}
