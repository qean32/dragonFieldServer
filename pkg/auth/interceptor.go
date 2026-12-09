package auth

import (
	"context"
	"dragonfieldserver/gen/api/auth"
	"strings"

	"log/slog"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

var publicMethods = map[string]bool{
	"/auth.AuthService/Registration":     true,
	auth.AuthService_Auth_FullMethodName: true,
	"/auth.AuthService/Refresh":          true,
	"/auth.AuthService/ResetPassword":    true,

	"/user.UserService/GetUser":  true,
	"/user.UserService/GetUsers": true,

	"/category.CategoryService/GetCategories": true,

	"/tag.TagService/GetTags": true,

	"/card.CardService/GetCard":  true,
	"/card.CardService/GetCards": true,

	"/grpc.health.v1.Health/Check": true,
}

func UnaryAuthInterceptor(jwt *JWTManager, log *slog.Logger) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		if _, ok := publicMethods[info.FullMethod]; ok {
			return handler(ctx, req)
		}

		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			return nil, status.Error(codes.Unauthenticated, "missing metadata")
		}

		tokens := md.Get("authorization")
		if len(tokens) == 0 {
			return nil, status.Error(codes.Unauthenticated, "missing token")
		}

		const prefix = "Bearer "
		raw := tokens[0]
		if !strings.HasPrefix(raw, prefix) {
			return nil, status.Error(codes.Unauthenticated, "invalid authorization header")
		}
		tokenStr := strings.TrimSpace(raw[len(prefix):])
		if tokenStr == "" {
			return nil, status.Error(codes.Unauthenticated, "invalid authorization header")
		}

		claims, err := jwt.ParseToken(tokenStr)
		if err != nil {
			log.Warn("auth: token parse failed", "error", err, "method", info.FullMethod)
			return nil, status.Error(codes.Unauthenticated, "invalid token")
		}

		ctx = WithUserID(ctx, claims.Id)
		return handler(ctx, req)
	}
}
