package interceptor

import (
	"context"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/status"
)

// MetricsFunc — ху для сбора метрик (легко подключить Prometheus/OpenTelemetry).
type MetricsFunc func(method string, code string, duration time.Duration)

// Metrics — unary interceptor, вызывающий переданную функцию после каждого RPC.
func Metrics(fn MetricsFunc) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		start := time.Now()
		resp, err := handler(ctx, req)
		fn(info.FullMethod, status.Code(err).String(), time.Since(start))
		return resp, err
	}
}