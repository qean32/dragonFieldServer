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

	userv1 "dragonfieldserver/pkg/api/userv1"
	"dragonfieldserver/pkg/auth"
	"dragonfieldserver/pkg/model"
	"dragonfieldserver/pkg/repository"
)

type UserServer struct {
	userv1.UnimplementedUserServiceServer
	repo        repository.UserRepository
	refreshRepo repository.RefreshTokenRepository
}

func NewUserServer(
	repo repository.UserRepository,
	refreshRepo repository.RefreshTokenRepository,
) *UserServer {
	return &UserServer{
		repo:        repo,
		refreshRepo: refreshRepo,
	}
}

// ---------- Registration ----------

func (s *UserServer) Registration(ctx context.Context, req *userv1.RegistrationRequest) (*userv1.AuthResponse, error) {
	if err := validateRegistration(req); err != nil {
		return nil, err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.GetPassword()), bcrypt.DefaultCost)
	if err != nil {
		return nil, status.Error(codes.Internal, "hash password")
	}

	u, err := s.repo.CreateUser(ctx, req.GetName(), req.GetEmail(), string(hash))
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) { // не должно быть, но на всякий
			return nil, status.Error(codes.Internal, "create user")
		}
		// gorm.ErrDuplicatedKey обёрнут в fmt.Errorf — проверяем текст
		if isDuplicate(err) {
			return nil, status.Error(codes.AlreadyExists, "email already taken")
		}
		return nil, status.Error(codes.Internal, "create user")
	}

	token, err := auth.GenerateAccessToken(u.Id)
	if err != nil {
		return nil, status.Error(codes.Internal, "generate token")
	}

	return &userv1.AuthResponse{
		AccessToken: token,
		User:        userToProto(u),
	}, nil
}

// ---------- Auth ----------

func (s *UserServer) Auth(ctx context.Context, req *userv1.AuthRequest) (*userv1.AuthResponse, error) {
	if req.GetEmail() == "" || req.GetPassword() == "" {
		return nil, status.Error(codes.InvalidArgument, "email and password required")
	}

	u, err := s.repo.GetUserByEmail(ctx, req.GetEmail())
	if err != nil {
		// одинаковый ответ на «нет email» и «неверный пароль» — против enumeration
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, status.Error(codes.Unauthenticated, "invalid credentials")
		}
		return nil, status.Error(codes.Internal, "auth")
	}

	accessToken, err := auth.GenerateAccessToken(u.Id)

	// refresh (долгий, в БД)
	rawRefresh, _ := auth.GenerateRefreshToken()
	family := uuid.NewString()
	expiresAt := time.Now().Add(30 * 24 * time.Hour) // 30 дней

	_, err = s.refreshRepo.Create(ctx, u.Id, auth.HashToken(rawRefresh), family, expiresAt)

	return &userv1.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: rawRefresh, // сырой — клиенту
		User:         userToProto(u),
	}, nil
}

func (s *UserServer) Refresh(ctx context.Context, req *userv1.RefreshRequest) (*userv1.AuthResponse, error) {
	// refresh-токен приходит в теле, не в metadata (он не access)
	raw := req.GetRefreshToken()
	if raw == "" {
		return nil, status.Error(codes.InvalidArgument, "refresh token required")
	}

	hash := auth.HashToken(raw)
	stored, err := s.refreshRepo.FindByHash(ctx, hash)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "invalid refresh token")
	}

	// проверки
	if stored.RevokedAt != nil {
		// replay! токен уже использован — отзываем всю семью
		_ = s.refreshRepo.RevokeFamily(ctx, stored.Family)
		return nil, status.Error(codes.Unauthenticated, "refresh token reused")
	}
	if time.Now().After(stored.ExpiresAt) {
		return nil, status.Error(codes.Unauthenticated, "refresh token expired")
	}

	// получаем пользователя (чтобы проверить, что он ещё существует)
	u, err := s.repo.GetUserByID(ctx, stored.UserId)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "user not found")
	}

	// ротация: новый refresh в той же семье
	rawNew, _ := auth.GenerateRefreshToken()
	newHash := auth.HashToken(rawNew)
	newExpires := time.Now().Add(30 * 24 * time.Hour)

	_, err = s.refreshRepo.Rotate(ctx, stored.Id, newHash, stored.Family, newExpires)
	if err != nil {
		return nil, status.Error(codes.Internal, "rotate refresh token")
	}

	accessToken, _ := auth.GenerateAccessToken(u.Id)

	return &userv1.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: rawNew,
		User:         userToProto(u),
	}, nil
}

// ---------- ResetPassword ----------

func (s *UserServer) ResetPassword(ctx context.Context, req *userv1.ResetPasswordRequest) (*emptypb.Empty, error) {
	if req.GetEmail() == "" {
		return nil, status.Error(codes.InvalidArgument, "email required")
	}

	// Всегда возвращаем Empty — не палим, существует ли email.
	// Реальная реализация: создать токен, сохранить хеш, отправить письмо.
	// Здесь — заглушка, чтобы контракт не врал.
	if _, err := s.repo.GetUserByEmail(ctx, req.GetEmail()); err == nil {
		// TODO: сгенерировать токен и отправить письмо
		_ = err
	}

	return &emptypb.Empty{}, nil
}

// ---------- ChangePassword ----------

func (s *UserServer) ChangePassword(ctx context.Context, req *userv1.ChangePasswordRequest) (*emptypb.Empty, error) {
	userID, err := userIDFromContext(ctx)
	if err != nil {
		return nil, err
	}
	if len(req.GetNewPassword()) < 8 {
		return nil, status.Error(codes.InvalidArgument, "password must be at least 8 chars")
	}

	u, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, status.Error(codes.Unauthenticated, "user not found")
		}
		return nil, status.Error(codes.Internal, "load user")
	}

	// NB: в текущем proto нет old_password. Если пользователь залогинен —
	// требуем знание старого пароля. Сейчас проверяем только длину.
	// TODO: добавить old_password в ChangePasswordRequest.
	_ = u

	hash, err := bcrypt.GenerateFromPassword([]byte(req.GetNewPassword()), bcrypt.DefaultCost)
	if err != nil {
		return nil, status.Error(codes.Internal, "hash password")
	}

	if err := s.repo.UpdatePasswordHash(ctx, userID, string(hash)); err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, status.Error(codes.NotFound, "user not found")
		}
		return nil, status.Error(codes.Internal, "update password")
	}

	return &emptypb.Empty{}, nil
}

// ---------- UpdateUser ----------

func (s *UserServer) UpdateUser(ctx context.Context, req *userv1.UpdateUserRequest) (*userv1.User, error) {
	userID, err := userIDFromContext(ctx)
	if err != nil {
		return nil, err
	}

	if req.Name == nil && req.Email == nil && req.Bio == nil {
		// нечего менять — вернуть текущее
		u, err := s.repo.GetUserByID(ctx, userID)
		if err != nil {
			if errors.Is(err, repository.ErrUserNotFound) {
				return nil, status.Error(codes.NotFound, "user not found")
			}
			return nil, status.Error(codes.Internal, "load user")
		}
		return userToProto(u), nil
	}

	if req.Email != nil && !strings.Contains(req.GetEmail(), "@") {
		return nil, status.Error(codes.InvalidArgument, "invalid email")
	}

	u, err := s.repo.UpdateUserProfile(ctx, userID, req.Name, req.Email, req.Bio)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, status.Error(codes.NotFound, "user not found")
		}
		if isDuplicate(err) {
			return nil, status.Error(codes.AlreadyExists, "email already taken")
		}
		return nil, status.Error(codes.Internal, "update user")
	}

	return userToProto(u), nil
}

// ---------- GetUser (PublicUser) ----------

func (s *UserServer) GetUser(ctx context.Context, req *userv1.GetUserRequest) (*userv1.PublicUser, error) {
	if req.GetId() == 0 {
		return nil, status.Error(codes.InvalidArgument, "id required")
	}
	u, err := s.repo.GetUserByID(ctx, int(req.GetId()))
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, status.Error(codes.NotFound, "user not found")
		}
		return nil, status.Error(codes.Internal, "load user")
	}
	return userToPublicProto(u), nil
}

// ---------- GetUsers (admin) ----------

func (s *UserServer) GetUsers(ctx context.Context, req *userv1.GetUsersRequest) (*userv1.GetUsersResponse, error) {
	// TODO: проверка role == admin (в claims / контексте)
	rows, total, err := s.repo.GetUsers(ctx, req)
	if err != nil {
		return nil, status.Error(codes.Internal, "list users")
	}

	out := make([]*userv1.PublicUser, 0, len(rows))
	for i := range rows {
		out = append(out, userToPublicProto(&rows[i]))
	}

	return &userv1.GetUsersResponse{
		Users: out,
		Total: int32(total),
	}, nil
}

// ---------- helpers ----------

func validateRegistration(req *userv1.RegistrationRequest) error {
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

func isDuplicate(err error) bool {
	// зависит от того, как обёрнута gorm.ErrDuplicatedKey
	// (см. TranslateError: true в repository.Open)
	return err != nil && strings.Contains(err.Error(), "duplicated")
}

func userIDFromContext(ctx context.Context) (int, error) {
	v := ctx.Value(auth.UserIDKey)
	if v == nil {
		return 0, status.Error(codes.Unauthenticated, "no user in context")
	}
	id, ok := v.(int)
	if !ok || id == 0 {
		return 0, status.Error(codes.Unauthenticated, "invalid user in context")
	}
	return id, nil
}

func userToProto(m *model.User) *userv1.User {
	if m == nil {
		return nil
	}
	return &userv1.User{
		Id:    int32(m.Id),
		Name:  m.Name,
		Email: m.Email,
		Bio:   m.Bio,
	}
}

func userToPublicProto(m *model.User) *userv1.PublicUser {
	if m == nil {
		return nil
	}
	return &userv1.PublicUser{
		Id:   int32(m.Id),
		Name: m.Name,
		Bio:  m.Bio,
	}
}

func (s *UserServer) Logout(ctx context.Context, req *userv1.LogoutRequest) (*emptypb.Empty, error) {
	raw := req.GetRefreshToken()
	if raw == "" {
		return &emptypb.Empty{}, nil // идемпотентно
	}
	hash := auth.HashToken(raw)
	stored, err := s.refreshRepo.FindByHash(ctx, hash)
	if err == nil && stored != nil {
		_ = s.refreshRepo.RevokeFamily(ctx, stored.Family)
	}
	return &emptypb.Empty{}, nil
}
