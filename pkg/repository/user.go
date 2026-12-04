package repository

import (
	"context"
	"errors"
	"fmt"

	"google.golang.org/protobuf/types/known/emptypb"
	"gorm.io/gorm"

	userv1 "dragonfieldserver/pkg/api/userv1"
	"dragonfieldserver/pkg/model"
)

type UserRepository interface {
	// CRUD / чтение
	CreateUser(ctx context.Context, name, email, passwordHash string) (*model.User, error)
	GetUserByID(ctx context.Context, id int) (*model.User, error)
	GetUserByEmail(ctx context.Context, email string) (*model.User, error)
	GetUsers(ctx context.Context, req *userv1.GetUsersRequest) ([]model.User, int64, error)

	// Обновление профиля
	UpdateUserProfile(ctx context.Context, id int, name, email, bio *string) (*model.User, error)

	// Пароль (работает с хешами; хеширование — в сервисе)
	UpdatePasswordHash(ctx context.Context, id int, newHash string) error

	// Удаление (если понадобится)
	DeleteUser(ctx context.Context, id int) (*emptypb.Empty, error)
}

var ErrUserNotFound = errors.New("user not found")

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db: db}
}

var _ UserRepository = (*userRepository)(nil)

// ---------- Create ----------

func (r *userRepository) CreateUser(ctx context.Context, name, email, passwordHash string) (*model.User, error) {
	m := &model.User{
		Name:         name,
		Email:        email,
		PasswordHash: passwordHash,
	}
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, fmt.Errorf("user with email %q already exists: %w", email, err)
		}
		return nil, fmt.Errorf("create user: %w", err)
	}
	return m, nil
}

// ---------- Read ----------

func (r *userRepository) GetUserByID(ctx context.Context, id int) (*model.User, error) {
	var m model.User
	err := r.db.WithContext(ctx).First(&m, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrUserNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get user %d: %w", id, err)
	}
	return &m, nil
}

func (r *userRepository) GetUserByEmail(ctx context.Context, email string) (*model.User, error) {
	var m model.User
	err := r.db.WithContext(ctx).Where("email = ?", email).First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrUserNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get user by email: %w", err)
	}
	return &m, nil
}

func (r *userRepository) GetUsers(ctx context.Context, req *userv1.GetUsersRequest) ([]model.User, int64, error) {
	if req == nil {
		return nil, 0, errors.New("request is nil")
	}

	offset := int(req.GetOffset())
	if offset < 0 {
		offset = 0
	}
	limit := int(req.GetLimit())
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	q := r.db.WithContext(ctx).Model(&model.User{})
	if req.Search != nil && req.GetSearch() != "" {
		like := "%" + req.GetSearch() + "%"
		q = q.Where("name ILIKE ? OR email ILIKE ?", like, like)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count users: %w", err)
	}

	var rows []model.User
	if err := q.Order("id DESC").
		Offset(offset).
		Limit(limit).
		Find(&rows).Error; err != nil {
		return nil, 0, fmt.Errorf("list users: %w", err)
	}

	return rows, total, nil
}

// ---------- Update ----------

func (r *userRepository) UpdateUserProfile(ctx context.Context, id int, name, email, bio *string) (*model.User, error) {
	updates := map[string]any{}
	if name != nil {
		updates["name"] = *name
	}
	if email != nil {
		updates["email"] = *email
	}
	if bio != nil {
		updates["bio"] = *bio
	}

	if len(updates) > 0 {
		res := r.db.WithContext(ctx).
			Model(&model.User{}).
			Where("id = ?", id).
			Updates(updates)
		if res.Error != nil {
			if errors.Is(res.Error, gorm.ErrDuplicatedKey) {
				return nil, fmt.Errorf("email already taken: %w", res.Error)
			}
			return nil, fmt.Errorf("update user %d: %w", id, res.Error)
		}
	}

	var m model.User
	if err := r.db.WithContext(ctx).First(&m, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("reload user %d: %w", id, err)
	}
	return &m, nil
}

func (r *userRepository) UpdatePasswordHash(ctx context.Context, id int, newHash string) error {
	res := r.db.WithContext(ctx).
		Model(&model.User{}).
		Where("id = ?", id).
		Update("password_hash", newHash)
	if res.Error != nil {
		return fmt.Errorf("update password for user %d: %w", id, res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrUserNotFound
	}
	return nil
}

// ---------- Delete ----------

func (r *userRepository) DeleteUser(ctx context.Context, id int) (*emptypb.Empty, error) {
	res := r.db.WithContext(ctx).Delete(&model.User{}, id)
	if res.Error != nil {
		return nil, fmt.Errorf("delete user %d: %w", id, res.Error)
	}
	if res.RowsAffected == 0 {
		return nil, ErrUserNotFound
	}
	return &emptypb.Empty{}, nil
}

// ---------- converters ----------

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
