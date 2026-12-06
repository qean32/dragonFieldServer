package auth

import (
	"context"
	"strings"

	"log/slog"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

var publicMethods = map[string]bool{
	"/auth.UserService/Registration": true,
	"/auth.UserService/Auth":         true,
	"/auth.UserService/Refresh":      true,
	"/grpc.health.v1.Health/Check":   true,
}

func UnaryAuthInterceptor(
	ctx context.Context,
	req interface{},
	info *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
) (interface{}, error) {

	if publicMethods[info.FullMethod] {
		return handler(ctx, req)
	}

	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "missing metadata")
	}

	tokens := md["authorization"]
	if len(tokens) == 0 {
		return nil, status.Error(codes.Unauthenticated, "missing token")
	}

	tokenStr := strings.TrimPrefix(tokens[0], "Bearer ")
	claims, err := ParseToken(tokenStr)
	if err != nil {
		slog.Warn("auth: token parse failed", "error", err)
		return nil, status.Error(codes.Unauthenticated, "invalid token")
	}

	ctx = WithUserID(ctx, claims.UserId)
	return handler(ctx, req)
}
