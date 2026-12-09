package repository

import (
	"context"
	"errors"

	"gorm.io/gorm"

	user "dragonfieldserver/gen/api/user"
	"dragonfieldserver/pkg/model"
)

const (
	defaultTake = 20
	maxTake     = 100
)

type UserRepository interface {
	GetUser(ctx context.Context, id int) (*model.User, error)
	CreateUser(ctx context.Context, name, email, passwordHash string) (*model.User, error)
	GetUsers(ctx context.Context, req *user.GetUsersRequest) ([]model.User, int64, error)
	UpdateUser(ctx context.Context, id int, name, bio *string) (*model.User, error)
	GetUserByEmail(ctx context.Context, email string) (*model.User, error)
	GetPublicUser(ctx context.Context, id int) (*user.PublicUser, error)
}

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db: db}
}

var _ UserRepository = (*userRepository)(nil)

func (r *userRepository) GetUserByEmail(ctx context.Context, email string) (*model.User, error) {
	if email == "" {
		return nil, Requiredf("email")
	}

	var m model.User
	err := r.db.WithContext(ctx).Where("email = ?", email).First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, NotFoundf("user with email %q", email)
	}
	if err != nil {
		return nil, Wrap(err, "get user by email")
	}
	return &m, nil
}

func (r *userRepository) CreateUser(ctx context.Context, name, email, passwordHash string) (*model.User, error) {
	if name == "" {
		return nil, Requiredf("name")
	}
	if email == "" {
		return nil, Requiredf("email")
	}
	if passwordHash == "" {
		return nil, Requiredf("password_hash")
	}

	m := &model.User{
		Name:         name,
		Email:        email,
		PasswordHash: passwordHash,
	}
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, AlreadyExistsf("user with email %q", email)
		}
		return nil, Wrap(err, "create user")
	}
	return m, nil
}

func (r *userRepository) GetUser(ctx context.Context, id int) (*model.User, error) {
	if id == 0 {
		return nil, Requiredf("id")
	}

	var m model.User
	err := r.db.WithContext(ctx).First(&m, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, NotFoundf("user %d", id)
	}
	if err != nil {
		return nil, Wrap(err, "get user %d", id)
	}
	return &m, nil
}

func (r *userRepository) GetPublicUser(ctx context.Context, id int) (*user.PublicUser, error) {
	if id == 0 {
		return nil, Requiredf("id")
	}

	var m model.User
	err := r.db.WithContext(ctx).Select("id", "name", "bio").First(&m, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, NotFoundf("user %d", id)
	}
	if err != nil {
		return nil, Wrap(err, "get public user %d", id)
	}
	return &user.PublicUser{
		Id:   int32(m.Id),
		Name: m.Name,
		Bio:  m.Bio,
	}, nil
}

func (r *userRepository) GetUsers(ctx context.Context, req *user.GetUsersRequest) ([]model.User, int64, error) {
	if req == nil {
		return nil, 0, ErrReqNil
	}

	skip := int(req.GetSkip())
	if skip < 0 {
		skip = 0
	}
	take := int(req.GetTake())
	if take <= 0 {
		take = defaultTake
	}
	if take > 30 {
		take = maxTake
	}

	q := r.db.WithContext(ctx).Model(&model.User{})
	if req.Search != nil && req.GetSearch() != "" {
		like := "%" + req.GetSearch() + "%"
		q = q.Where("name ILIKE ? OR email ILIKE ?", like, like)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, Wrap(err, "count users")
	}

	var rows []model.User
	if err := q.Order("id DESC").
		Offset(skip).
		Limit(take).
		Find(&rows).Error; err != nil {
		return nil, 0, Wrap(err, "list users")
	}

	return rows, total, nil
}

func (r *userRepository) UpdateUser(ctx context.Context, id int, name, bio *string) (*model.User, error) {
	if id == 0 {
		return nil, Requiredf("id")
	}

	updates := map[string]any{}
	if name != nil {
		updates["name"] = *name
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
			return nil, Wrap(res.Error, "update user %d", id)
		}
		if res.RowsAffected == 0 {
			return nil, NotFoundf("user %d", id)
		}
	}

	var m model.User
	if err := r.db.WithContext(ctx).First(&m, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, NotFoundf("user %d", id)
		}
		return nil, Wrap(err, "reload user %d", id)
	}
	return &m, nil
}

func userToProto(m *model.User) *user.User {
	if m == nil {
		return nil
	}
	out := &user.User{
		Id:    int32(m.Id),
		Name:  m.Name,
		Email: m.Email,
		Bio:   m.Bio,
	}
	if m.Role != "" {
		out.Role = m.Role
	}
	return out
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
