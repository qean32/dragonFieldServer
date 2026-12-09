package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"

	auth "dragonfieldserver/gen/api/auth"
	authpkg "dragonfieldserver/pkg/auth"
	"dragonfieldserver/pkg/model"
	"dragonfieldserver/pkg/repository"
)

const (
	refreshTokenTTL = 30 * 24 * time.Hour
	minPasswordLen  = 8
)

type AuthServer struct {
	auth.UnimplementedAuthServiceServer
	repo        repository.AuthRepository
	userRepo    repository.UserRepository
	refreshRepo repository.RefreshTokenRepository
	jwt         *authpkg.JWTManager
}

func NewAuthServer(
	repo repository.AuthRepository,
	userRepo repository.UserRepository,
	refreshRepo repository.RefreshTokenRepository,
	jwt *authpkg.JWTManager,
) *AuthServer {
	return &AuthServer{
		repo:        repo,
		userRepo:    userRepo,
		refreshRepo: refreshRepo,
		jwt:         jwt,
	}
}

func (s *AuthServer) Registration(ctx context.Context, req *auth.RegistrationRequest) (*auth.AuthResponse, error) {
	if err := validateRegistration(req); err != nil {
		return nil, err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.GetPassword()), bcrypt.DefaultCost)
	if err != nil {
		return nil, status.Error(codes.Internal, "hash password")
	}

	u, err := s.userRepo.CreateUser(ctx, req.GetName(), req.GetEmail(), string(hash))
	if err != nil {
		return nil, mapAuthError(err)
	}

	return s.issueTokens(ctx, u)
}

func (s *AuthServer) Auth(ctx context.Context, req *auth.AuthRequest) (*auth.AuthResponse, error) {
	if req == nil || strings.TrimSpace(req.GetEmail()) == "" || req.GetPassword() == "" {
		return nil, status.Error(codes.InvalidArgument, "email and password required")
	}

	u, err := s.userRepo.GetUserByEmail(ctx, strings.TrimSpace(req.GetEmail()))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, status.Error(codes.Unauthenticated, "invalid credentials")
		}
		return nil, mapAuthError(err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(req.GetPassword())); err != nil {
		return nil, status.Error(codes.Unauthenticated, "invalid credentials")
	}

	return s.issueTokens(ctx, u)
}

func (s *AuthServer) Refresh(ctx context.Context, req *auth.RefreshRequest) (*auth.AuthResponse, error) {
	if req == nil || req.GetRefreshToken() == "" {
		return nil, status.Error(codes.InvalidArgument, "refresh_token required")
	}

	hash := authpkg.HashToken(req.GetRefreshToken())
	stored, err := s.refreshRepo.FindByHash(ctx, hash)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, status.Error(codes.Unauthenticated, "invalid refresh token")
		}
		return nil, mapAuthError(err)
	}

	if stored.RevokedAt != nil {
		_ = s.refreshRepo.RevokeFamily(ctx, stored.Family)
		return nil, status.Error(codes.Unauthenticated, "refresh token revoked")
	}
	if time.Now().After(stored.ExpiresAt) {
		return nil, status.Error(codes.Unauthenticated, "refresh token expired")
	}

	u, err := s.userRepo.GetUser(ctx, stored.UserId)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, status.Error(codes.Unauthenticated, "user not found")
		}
		return nil, mapAuthError(err)
	}

	rawNew, err := authpkg.GenerateRefreshToken()
	if err != nil {
		return nil, status.Error(codes.Internal, "generate refresh token")
	}
	newHash := authpkg.HashToken(rawNew)
	newExpires := time.Now().Add(refreshTokenTTL)

	if _, err := s.refreshRepo.Rotate(ctx, stored.Id, newHash, stored.Family, newExpires); err != nil {
		if errors.Is(err, repository.ErrRefreshTokenAlreadyRevoked) {
			_ = s.refreshRepo.RevokeFamily(ctx, stored.Family)
			return nil, status.Error(codes.Unauthenticated, "refresh token already revoked")
		}
		return nil, mapAuthError(err)
	}

	accessToken, err := s.jwt.GenerateAccessToken(u)
	if err != nil {
		return nil, status.Error(codes.Internal, "generate access token")
	}

	return &auth.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: rawNew,
		User:         userToProto(u),
	}, nil
}

func (s *AuthServer) Logout(ctx context.Context, req *auth.LogoutRequest) (*emptypb.Empty, error) {
	if req == nil || req.GetRefreshToken() == "" {
		return &emptypb.Empty{}, nil
	}

	hash := authpkg.HashToken(req.GetRefreshToken())
	stored, err := s.refreshRepo.FindByHash(ctx, hash)
	if err == nil && stored != nil {
		_ = s.refreshRepo.RevokeFamily(ctx, stored.Family)
	}
	return &emptypb.Empty{}, nil
}

func (s *AuthServer) ResetPassword(ctx context.Context, req *auth.ResetPasswordRequest) (*emptypb.Empty, error) {
	if req == nil || strings.TrimSpace(req.GetEmail()) == "" {
		return nil, status.Error(codes.InvalidArgument, "email required")
	}

	// Намеренно не раскрываем, существует ли email
	if _, err := s.userRepo.GetUserByEmail(ctx, strings.TrimSpace(req.GetEmail())); err != nil &&
		!errors.Is(err, repository.ErrNotFound) {
		return nil, mapAuthError(err)
	}

	return &emptypb.Empty{}, nil
}

func (s *AuthServer) ChangePassword(ctx context.Context, req *auth.ChangePasswordRequest) (*emptypb.Empty, error) {
	userID, err := authpkg.UserIdFromContext(ctx)
	if err != nil {
		return nil, err
	}
	if req == nil || len(req.GetPassword()) < minPasswordLen {
		return nil, status.Errorf(codes.InvalidArgument, "password must be at least %d chars", minPasswordLen)
	}

	u, err := s.userRepo.GetUser(ctx, userID)
	if err != nil {
		return nil, mapAuthError(err)
	}

	// В proto нет old_password — сравнивать нечего.
	// Если пользователь уже установил этот же пароль — возвращаем OK.
	if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(req.GetPassword())) == nil {
		return &emptypb.Empty{}, nil
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.GetPassword()), bcrypt.DefaultCost)
	if err != nil {
		return nil, status.Error(codes.Internal, "hash password")
	}

	if err := s.repo.UpdatePasswordHash(ctx, userID, string(hash)); err != nil {
		return nil, mapAuthError(err)
	}

	// После смены пароля отзываем все refresh-токены пользователя — опционально,
	// но безопаснее: старая сессия не должна жить после смены пароля.
	// Если у repo есть метод RevokeAllForUser — раскомментируйте:
	// if err := s.refreshRepo.RevokeAllForUser(ctx, userID); err != nil {
	//     return nil, mapAuthError(err)
	// }

	return &emptypb.Empty{}, nil
}

func (s *AuthServer) issueTokens(ctx context.Context, u *model.User) (*auth.AuthResponse, error) {
	if u == nil || u.Id <= 0 {
		return nil, status.Error(codes.Internal, "invalid user")
	}

	accessToken, err := s.jwt.GenerateAccessToken(u)
	if err != nil {
		return nil, status.Error(codes.Internal, "generate access token")
	}

	rawRefresh, err := authpkg.GenerateRefreshToken()
	if err != nil {
		return nil, status.Error(codes.Internal, "generate refresh token")
	}

	family := uuid.NewString()
	expiresAt := time.Now().Add(refreshTokenTTL)

	if _, err := s.refreshRepo.Create(ctx, u.Id, authpkg.HashToken(rawRefresh), family, expiresAt); err != nil {
		return nil, mapAuthError(err)
	}

	return &auth.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: rawRefresh,
		User:         userToProto(u),
	}, nil
}

func validateRegistration(req *auth.RegistrationRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, "request is nil")
	}
	if strings.TrimSpace(req.GetName()) == "" {
		return status.Error(codes.InvalidArgument, "name required")
	}
	if !strings.Contains(req.GetEmail(), "@") || strings.TrimSpace(req.GetEmail()) != req.GetEmail() {
		return status.Error(codes.InvalidArgument, "invalid email")
	}
	if len(req.GetPassword()) < minPasswordLen {
		return status.Errorf(codes.InvalidArgument, "password must be at least %d chars", minPasswordLen)
	}
	return nil
}

func mapAuthError(err error) error {
	if err == nil {
		return nil
	}
	if st, ok := status.FromError(err); ok && st.Code() != codes.Unknown {
		return err
	}

	switch {
	case errors.Is(err, repository.ErrNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, repository.ErrAlreadyExists):
		return status.Error(codes.AlreadyExists, err.Error())
	case errors.Is(err, repository.ErrRequired),
		errors.Is(err, repository.ErrReqNil):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, repository.ErrUnauthorized):
		return status.Error(codes.Unauthenticated, err.Error())
	case errors.Is(err, repository.ErrRefreshTokenAlreadyRevoked):
		return status.Error(codes.Unauthenticated, "refresh token already revoked")
	case errors.Is(err, context.Canceled):
		return status.Error(codes.Canceled, "request canceled")
	case errors.Is(err, context.DeadlineExceeded):
		return status.Error(codes.DeadlineExceeded, "deadline exceeded")
	default:
		return status.Error(codes.Internal, "internal error")
	}
}
