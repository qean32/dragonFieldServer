package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"

	"google.golang.org/grpc"
	"gorm.io/gorm"

	"dfserver/cmd/config"
	"dfserver/cmd/interceptor"
	"dfserver/gen/api/auth"
	"dfserver/gen/api/card"
	"dfserver/gen/api/category"
	"dfserver/gen/api/comment"
	"dfserver/gen/api/stat"
	"dfserver/gen/api/tag"
	"dfserver/gen/api/user"
	authpkg "dfserver/pkg/auth"
	"dfserver/pkg/repository"
	"dfserver/pkg/service"
	"dfserver/pkg/storage"
)

type Server struct {
	grpc            *grpc.Server
	httpSrv         *http.Server
	db              *gorm.DB
	addr            string
	httpAddr        string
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
	statRepo := repository.NewStatRepository(db)
	commentRepo := repository.NewCommentRepository(db, st)

	authSrv := service.NewAuthServer(authRepo, userRepo, refreshRepo, jwtMgr)
	userSrv := service.NewUserServer(userRepo)
	cardSrv := service.NewCardServer(cardRepo)
	tagSrv := service.NewTagServer(tagRepo)
	categorySrv := service.NewCategoryServer(categoryRepo)
	statSrv := service.NewStatServer(statRepo)
	commentSrv := service.NewCommentServer(commentRepo)

	auth.RegisterAuthServiceServer(s, authSrv)
	user.RegisterUserServiceServer(s, userSrv)
	card.RegisterCardServiceServer(s, cardSrv)
	tag.RegisterTagServiceServer(s, tagSrv)
	category.RegisterCategoryServiceServer(s, categorySrv)
	stat.RegisterStatServiceServer(s, statSrv)
	comment.RegisterCommentServiceServer(s, commentSrv)

	httpSrv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           uploadsHandler(cfg.StorageDir),
		ReadHeaderTimeout: 5 * time.Second,
	}

	return &Server{
		grpc:            s,
		httpSrv:         httpSrv,
		db:              db,
		addr:            cfg.Addr,
		httpAddr:        cfg.HTTPAddr,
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

	errCh := make(chan error, 2)

	go func() {
		if err := s.grpc.Serve(lis); err != nil && !errors.Is(err, grpc.ErrServerStopped) {
			errCh <- fmt.Errorf("grpc serve: %w", err)
		}
	}()

	go func() {
		s.log.Info("http server listening", "addr", s.httpAddr)
		if err := s.httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- fmt.Errorf("http serve: %w", err)
		}
	}()

	select {
	case <-ctx.Done():
		s.log.Info("shutting down servers...")

		shutdownCtx, cancel := context.WithTimeout(context.Background(), s.shutdownTimeout)
		defer cancel()

		done := make(chan struct{})
		go func() {
			s.grpc.GracefulStop()
			close(done)
		}()
		select {
		case <-done:
			s.log.Info("grpc server stopped gracefully")
		case <-shutdownCtx.Done():
			s.log.Warn("grpc graceful shutdown timed out, forcing stop")
			s.grpc.Stop()
		}

		if err := s.httpSrv.Shutdown(shutdownCtx); err != nil {
			s.log.Warn("http shutdown", "err", err)
			_ = s.httpSrv.Close()
		} else {
			s.log.Info("http server stopped gracefully")
		}

		return nil
	case err := <-errCh:
		return err
	}
}

func (s *Server) Close() error {
	if s.db == nil {
		return nil
	}
	sqlDB, err := s.db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

func uploadsHandler(dir string) http.Handler {
	mux := http.NewServeMux()
	fs := http.StripPrefix("/uploads/", http.FileServer(http.Dir(dir)))

	mux.Handle("/uploads/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/uploads/" || r.URL.Path == "/uploads" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		fs.ServeHTTP(w, r)
	}))

	return mux
}
