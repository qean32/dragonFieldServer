package main

import (
	"context"
	"dragonfieldserver/cmd/interceptor"
	"dragonfieldserver/gen/api/auth"
	"dragonfieldserver/gen/api/card"
	"dragonfieldserver/gen/api/category"
	"dragonfieldserver/gen/api/tag"
	"dragonfieldserver/gen/api/user"
	authpkg "dragonfieldserver/pkg/auth"
	"dragonfieldserver/pkg/repository"
	"dragonfieldserver/pkg/service"
	"log/slog"
	"net"
	"time"

	"google.golang.org/grpc"
)

type Server struct {
	grpc *grpc.Server
	addr string
	log  *slog.Logger
}

func New(addr string, log *slog.Logger) *Server {
	s := grpc.NewServer(
		grpc.UnaryInterceptor(authpkg.UnaryAuthInterceptor),
		grpc.ChainUnaryInterceptor(
			interceptor.Recovery(log),
			interceptor.RequestID(),
			interceptor.Logging(log),
			interceptor.Metrics(func(method, code string, d time.Duration) {
				log.Debug("metrics", "method", method, "code", code, "duration", d)
			}),
		),
	)
	db, err := repository.Open()
	if err != nil {
		// log.Fatalf("не удалось открыть базу: %v", err)
	}
	cardRepo := repository.NewCardRepository(db)
	tagRepo := repository.NewTagRepository(db)
	userRepo := repository.NewUserRepository(db)
	categoryRepo := repository.NewCategoryRepository(db)
	refreshRepo := repository.NewRefreshTokenRepository(db)
	authRepo := repository.NewAuthRepository(db)

	// 3. gRPC-серверы (по одному на сервис)
	cardSrv := service.NewCardServer(cardRepo)
	categorySrv := service.NewCategoryServer(categoryRepo)
	tagSrv := service.NewTagServer(tagRepo)
	userSrv := service.NewUserServer(userRepo)
	authSrv := service.NewAuthServer(authRepo, userRepo, refreshRepo)

	card.RegisterCardServiceServer(s, cardSrv)
	tag.RegisterTagServiceServer(s, tagSrv)
	user.RegisterUserServiceServer(s, userSrv)
	category.RegisterCategoryServiceServer(s, categorySrv)
	auth.RegisterUserServiceServer(s, authSrv)

	return &Server{grpc: s, addr: addr, log: log}
}

func (s *Server) Start(ctx context.Context) error {
	lis, err := net.Listen("tcp", s.addr)
	if err != nil {
		return err
	}
	s.log.Info("grpc server listening", "addr", s.addr)

	errCh := make(chan error, 1)
	go func() {
		errCh <- s.grpc.Serve(lis)
	}()

	select {
	case <-ctx.Done():
		s.log.Info("shutting down grpc server...")
		done := make(chan struct{})
		go func() {
			s.grpc.GracefulStop()
			close(done)
		}()
		select {
		case <-done:
		case <-time.After(10 * time.Second):
			s.grpc.Stop() // force
		}
		return nil
	case err := <-errCh:
		return err
	}
}
