package auth

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ctxKey int

const (
	userIdKey ctxKey = iota + 1
)

func WithUserID(ctx context.Context, id int) context.Context {
	return context.WithValue(ctx, userIdKey, id)
}

func UserIdFromContext(ctx context.Context) (int, error) {
	if ctx == nil {
		return 0, status.Error(codes.Unauthenticated, "no user in context")
	}

	v := ctx.Value(userIdKey)
	if v == nil {
		return 0, status.Error(codes.Unauthenticated, "no user in context")
	}

	id, ok := v.(int)
	if !ok || id <= 0 {
		return 0, status.Error(codes.Unauthenticated, "invalid user in context")
	}
	return id, nil
}
