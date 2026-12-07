package interceptor

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"google.golang.org/grpc"
)

const requestIDKey = "request-id"

func RequestID() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		id := uuid.NewString()
		ctx = context.WithValue(ctx, requestIDKey, id)
		resp, err := handler(ctx, req)
		return resp, err
	}
}

func GetRequestID(ctx context.Context) string {
	if v := ctx.Value(requestIDKey); v != nil {
		if id, ok := v.(string); ok {
			return id
		}
	}
	return fmt.Sprintf("unknown-%s", uuid.NewString()[:8])
}
