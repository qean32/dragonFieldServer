package interceptor

import (
	"context"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/status"
)

type MetricsFunc func(method string, code string, duration time.Duration)

func Metrics(fn MetricsFunc) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		start := time.Now()
		resp, err := handler(ctx, req)
		fn(info.FullMethod, status.Code(err).String(), time.Since(start))
		return resp, err
	}
}
