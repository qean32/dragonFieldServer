package auth

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ctxKey int

const UserIdKey ctxKey = 1

func WithUserID(ctx context.Context, id int) context.Context {
	return context.WithValue(ctx, UserIdKey, id)
}

func UserIdFromContext(ctx context.Context) (int, error) {
	v := ctx.Value(UserIdKey)
	if v == nil {
		return 0, status.Error(codes.Unauthenticated, "no user in context")
	}
	id, ok := v.(int)
	if !ok || id == 0 {
		return 0, status.Error(codes.Unauthenticated, "invalid user in context")
	}
	return id, nil
}
