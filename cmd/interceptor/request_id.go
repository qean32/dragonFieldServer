package interceptor

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"google.golang.org/grpc"
)

const requestIDKey = "request-id"

// RequestID — unary interceptor, добавляющий уникальный request-id в контекст.
// Полезен для трассировки запросов между инстансами при горизонтальном масштабировании.
func RequestID() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		id := uuid.NewString()
		ctx = context.WithValue(ctx, requestIDKey, id)
		resp, err := handler(ctx, req)
		return resp, err
	}
}

// GetRequestID возвращает request-id из контекста (для логирования/трейсинга).
func GetRequestID(ctx context.Context) string {
	if v := ctx.Value(requestIDKey); v != nil {
		if id, ok := v.(string); ok {
			return id
		}
	}
	return fmt.Sprintf("unknown-%s", uuid.NewString()[:8])
}