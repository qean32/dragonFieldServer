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
	"dragonfieldserver/pkg/repository"
)

type AuthServer struct {
	auth.UnimplementedUserServiceServer
	repo        repository.AuthRepository
	userRepo    repository.UserRepository
	refreshRepo repository.RefreshTokenRepository
}

func NewAuthServer(
	repo repository.AuthRepository,
	userRepo repository.UserRepository,
	refreshRepo repository.RefreshTokenRepository,
) *AuthServer {
	return &AuthServer{
		repo:        repo,
		userRepo:    userRepo,
		refreshRepo: refreshRepo,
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
		switch {
		case errors.Is(err, repository.ErrAlreadyExists):
			return nil, status.Error(codes.AlreadyExists, "email already taken")
		case errors.Is(err, repository.ErrReqNil),
			errors.Is(err, repository.ErrRequired):
			return nil, status.Error(codes.InvalidArgument, err.Error())
		default:
			return nil, status.Error(codes.Internal, "create user")
		}
	}

	accessToken, err := authpkg.GenerateAccessToken(u.Id)
	if err != nil {
		return nil, status.Error(codes.Internal, "generate token")
	}

	rawRefresh, err := authpkg.GenerateRefreshToken()
	if err != nil {
		return nil, status.Error(codes.Internal, "generate refresh token")
	}

	family := uuid.NewString()
	expiresAt := time.Now().Add(30 * 24 * time.Hour)

	if _, err := s.refreshRepo.Create(ctx, u.Id, authpkg.HashToken(rawRefresh), family, expiresAt); err != nil {
		return nil, status.Error(codes.Internal, "create refresh token")
	}

	return &auth.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: rawRefresh,
		User:         userToProto(u),
	}, nil
}

func (s *AuthServer) Auth(ctx context.Context, req *auth.AuthRequest) (*auth.AuthResponse, error) {
	if req.GetEmail() == "" || req.GetPassword() == "" {
		return nil, status.Error(codes.InvalidArgument, "email and password required")
	}

	u, err := s.userRepo.GetUserByEmail(ctx, req.GetEmail())
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, status.Error(codes.Unauthenticated, "invalid credentials")
		}
		return nil, status.Error(codes.Internal, "auth")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(req.GetPassword())); err != nil {
		return nil, status.Error(codes.Unauthenticated, "invalid credentials")
	}

	accessToken, err := authpkg.GenerateAccessToken(u.Id)
	if err != nil {
		return nil, status.Error(codes.Internal, "generate access token")
	}

	rawRefresh, err := authpkg.GenerateRefreshToken()
	if err != nil {
		return nil, status.Error(codes.Internal, "generate refresh token")
	}

	family := uuid.NewString()
	expiresAt := time.Now().Add(30 * 24 * time.Hour)

	if _, err := s.refreshRepo.Create(ctx, u.Id, authpkg.HashToken(rawRefresh), family, expiresAt); err != nil {
		return nil, status.Error(codes.Internal, "create refresh token")
	}

	return &auth.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: rawRefresh,
		User:         userToProto(u),
	}, nil
}

func (s *AuthServer) Refresh(ctx context.Context, req *auth.RefreshRequest) (*auth.AuthResponse, error) {
	raw := req.GetRefreshToken()
	if raw == "" {
		return nil, status.Error(codes.InvalidArgument, "refresh token required")
	}

	hash := authpkg.HashToken(raw)
	stored, err := s.refreshRepo.FindByHash(ctx, hash)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, status.Error(codes.Unauthenticated, "invalid refresh token")
		}
		return nil, status.Error(codes.Internal, "find refresh token")
	}

	if stored.RevokedAt != nil {
		_ = s.refreshRepo.RevokeFamily(ctx, stored.Family)
		return nil, status.Error(codes.Unauthenticated, "refresh token reused")
	}
	if time.Now().After(stored.ExpiresAt) {
		return nil, status.Error(codes.Unauthenticated, "refresh token expired")
	}

	u, err := s.userRepo.GetUser(ctx, stored.UserId)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, status.Error(codes.Unauthenticated, "user not found")
		}
		return nil, status.Error(codes.Internal, "load user")
	}

	rawNew, err := authpkg.GenerateRefreshToken()
	if err != nil {
		return nil, status.Error(codes.Internal, "generate refresh token")
	}
	newHash := authpkg.HashToken(rawNew)
	newExpires := time.Now().Add(30 * 24 * time.Hour)

	if _, err := s.refreshRepo.Rotate(ctx, stored.Id, newHash, stored.Family, newExpires); err != nil {
		if errors.Is(err, repository.ErrRefreshTokenAlreadyRevoked) {
			_ = s.refreshRepo.RevokeFamily(ctx, stored.Family)
			return nil, status.Error(codes.Unauthenticated, "refresh token reused")
		}
		return nil, status.Error(codes.Internal, "rotate refresh token")
	}

	accessToken, err := authpkg.GenerateAccessToken(u.Id)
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
	raw := req.GetRefreshToken()
	if raw == "" {
		return &emptypb.Empty{}, nil
	}
	hash := authpkg.HashToken(raw)
	stored, err := s.refreshRepo.FindByHash(ctx, hash)
	if err == nil && stored != nil {
		_ = s.refreshRepo.RevokeFamily(ctx, stored.Family)
	}
	return &emptypb.Empty{}, nil
}

func (s *AuthServer) ResetPassword(ctx context.Context, req *auth.ResetPasswordRequest) (*emptypb.Empty, error) {
	if req.GetEmail() == "" {
		return nil, status.Error(codes.InvalidArgument, "email required")
	}

	if _, err := s.userRepo.GetUserByEmail(ctx, req.GetEmail()); err == nil {
		_ = err
	}

	return &emptypb.Empty{}, nil
}

func (s *AuthServer) ChangePassword(ctx context.Context, req *auth.ChangePasswordRequest) (*emptypb.Empty, error) {
	userID, err := userIDFromContext(ctx)
	if err != nil {
		return nil, err
	}
	if len(req.GetPassword()) < 8 {
		return nil, status.Error(codes.InvalidArgument, "password must be at least 8 chars")
	}

	u, err := s.userRepo.GetUser(ctx, userID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, status.Error(codes.Unauthenticated, "user not found")
		}
		return nil, status.Error(codes.Internal, "load user")
	}

	if req.GetPassword() != "" {
		if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(req.GetPassword())); err != nil {
			return nil, status.Error(codes.Unauthenticated, "invalid old password")
		}
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.GetPassword()), bcrypt.DefaultCost)
	if err != nil {
		return nil, status.Error(codes.Internal, "hash password")
	}

	if err := s.repo.UpdatePasswordHash(ctx, userID, string(hash)); err != nil {
		switch {
		case errors.Is(err, repository.ErrNotFound):
			return nil, status.Error(codes.NotFound, "user not found")
		case errors.Is(err, repository.ErrRequired),
			errors.Is(err, repository.ErrReqNil):
			return nil, status.Error(codes.InvalidArgument, err.Error())
		default:
			return nil, status.Error(codes.Internal, "update password")
		}
	}

	return &emptypb.Empty{}, nil
}

func validateRegistration(req *auth.RegistrationRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, "request is nil")
	}
	if strings.TrimSpace(req.GetName()) == "" {
		return status.Error(codes.InvalidArgument, "name required")
	}
	if !strings.Contains(req.GetEmail(), "@") {
		return status.Error(codes.InvalidArgument, "invalid email")
	}
	if len(req.GetPassword()) < 8 {
		return status.Error(codes.InvalidArgument, "password must be at least 8 chars")
	}
	return nil
}
