package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"time"

	"google.golang.org/grpc"

	"dragonfieldserver/cmd/config"
	"dragonfieldserver/cmd/interceptor"
	"dragonfieldserver/gen/api/auth"
	"dragonfieldserver/gen/api/card"
	"dragonfieldserver/gen/api/category"
	"dragonfieldserver/gen/api/tag"
	"dragonfieldserver/gen/api/user"
	authpkg "dragonfieldserver/pkg/auth"
	"dragonfieldserver/pkg/repository"
	"dragonfieldserver/pkg/service"
	"dragonfieldserver/pkg/storage"
)

type Server struct {
	grpc            *grpc.Server
	addr            string
	log             *slog.Logger
	shutdownTimeout time.Duration
}

func New(cfg config.Config, log *slog.Logger) (*Server, error) {
	db, err := repository.Open()
	if err != nil {
		return nil, err
	}

	st, err := storage.NewLocalStorage(cfg.StorageDir, cfg.StorageBaseURL)
	if err != nil {
		return nil, err
	}

	jwtMgr, err := authpkg.NewJWTManager([]byte(cfg.JWTSecret), cfg.AccessTokenTTL)
	if err != nil {
		return nil, err
	}

	s := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			interceptor.Recovery(log),
			interceptor.RequestID(),
			interceptor.Logging(log),
			interceptor.Metrics(func(method, code string, d time.Duration) {
				log.Debug("metrics", "method", method, "code", code, "duration", d)
			}),
			authpkg.UnaryAuthInterceptor(jwtMgr, log),
		),
	)

	authRepo := repository.NewAuthRepository(db)
	userRepo := repository.NewUserRepository(db)
	refreshRepo := repository.NewRefreshTokenRepository(db)
	cardRepo := repository.NewCardRepository(db, st)
	tagRepo := repository.NewTagRepository(db)
	categoryRepo := repository.NewCategoryRepository(db)

	authSrv := service.NewAuthServer(authRepo, userRepo, refreshRepo, jwtMgr)
	userSrv := service.NewUserServer(userRepo)
	cardSrv := service.NewCardServer(cardRepo)
	tagSrv := service.NewTagServer(tagRepo)
	categorySrv := service.NewCategoryServer(categoryRepo)

	auth.RegisterUserServiceServer(s, authSrv)
	user.RegisterUserServiceServer(s, userSrv)
	card.RegisterCardServiceServer(s, cardSrv)
	tag.RegisterTagServiceServer(s, tagSrv)
	category.RegisterCategoryServiceServer(s, categorySrv)

	return &Server{
		grpc:            s,
		addr:            cfg.Addr,
		log:             log,
		shutdownTimeout: cfg.ShutdownTimeout,
	}, nil
}

func (s *Server) Start(ctx context.Context) error {
	lis, err := net.Listen("tcp", s.addr)
	if err != nil {
		return err
	}
	s.log.Info("grpc server listening", "addr", s.addr)

	errCh := make(chan error, 1)
	go func() {
		if err := s.grpc.Serve(lis); err != nil && !errors.Is(err, grpc.ErrServerStopped) {
			errCh <- err
		}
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
			s.log.Info("grpc server stopped gracefully")
		case <-time.After(s.shutdownTimeout):
			s.log.Warn("graceful shutdown timed out, forcing stop")
			s.grpc.Stop()
		}
		return nil
	case err := <-errCh:
		return err
	}
}
