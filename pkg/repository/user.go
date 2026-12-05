package repository

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	user "dragonfieldserver/gen/api/user"
	"dragonfieldserver/pkg/model"
)

type UserRepository interface {
	GetUser(ctx context.Context, id int) (*model.User, error)
	CreateUser(ctx context.Context, name, email, passwordHash string) (*model.User, error)
	GetUsers(ctx context.Context, req *user.GetUsersRequest) ([]model.User, int64, error)
	UpdateUser(ctx context.Context, id int, name, email, bio *string) (*model.User, error)
	GetUserByEmail(ctx context.Context, email string) (*model.User, error)
}

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db: db}
}

var _ UserRepository = (*userRepository)(nil)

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

func (r *userRepository) GetUser(ctx context.Context, id int) (*model.User, error) {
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

func (r *userRepository) GetUsers(ctx context.Context, req *user.GetUsersRequest) ([]model.User, int64, error) {
	if req == nil {
		return nil, 0, errors.New("request is nil")
	}

	skip := int(req.GetSkip())
	if skip < 0 {
		skip = 0
	}
	take := int(req.GetTake())
	if take <= 0 || take > 100 {
		take = 20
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
		Offset(skip).
		Limit(take).
		Find(&rows).Error; err != nil {
		return nil, 0, fmt.Errorf("list users: %w", err)
	}

	return rows, total, nil
}

func (r *userRepository) UpdateUser(ctx context.Context, id int, name, email, bio *string) (*model.User, error) {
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

func userToProto(m *model.User) *user.User {
	if m == nil {
		return nil
	}
	return &user.User{
		Id:    int32(m.Id),
		Name:  m.Name,
		Email: m.Email,
		Bio:   m.Bio,
	}
}

func userToPublicProto(m *model.User) *user.PublicUser {
	if m == nil {
		return nil
	}
	return &user.PublicUser{
		Id:   int32(m.Id),
		Name: m.Name,
		Bio:  m.Bio,
	}
}
