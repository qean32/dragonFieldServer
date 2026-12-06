package repository

import (
	"context"

	"gorm.io/gorm"

	"dragonfieldserver/pkg/model"
)

type AuthRepository interface {
	UpdatePasswordHash(ctx context.Context, id int, newHash string) error
}

type authRepository struct {
	db *gorm.DB
}

func NewAuthRepository(db *gorm.DB) AuthRepository {
	return &authRepository{db: db}
}

var _ AuthRepository = (*authRepository)(nil)

func (r *authRepository) UpdatePasswordHash(ctx context.Context, id int, newHash string) error {
	if id == 0 {
		return Requiredf("id")
	}
	if newHash == "" {
		return Requiredf("new_hash")
	}

	res := r.db.WithContext(ctx).
		Model(&model.User{}).
		Where("id = ?", id).
		Update("password_hash", newHash)
	if res.Error != nil {
		return Wrap(res.Error, "update password hash for user %d", id)
	}
	if res.RowsAffected == 0 {
		return NotFoundf("user %d", id)
	}
	return nil
}
