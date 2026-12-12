package domain

import (
	"context"
	"errors"
)

type userContextKey struct{}

var ErrUnauthorized = errors.New("user ID is required")

func WithUserID(ctx context.Context, id int64) context.Context {
	return context.WithValue(ctx, userContextKey{}, id)
}

func UserID(ctx context.Context) (int64, error) {
	id, ok := ctx.Value(userContextKey{}).(int64)

	if !ok || id <= 0 {
		return 0, ErrUnauthorized
	}

	return id, nil
}
