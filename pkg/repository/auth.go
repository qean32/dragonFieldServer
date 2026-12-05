package repository

import (
	"context"
	"errors"
	"fmt"
	"gorm.io/gorm"

	"dragonfieldserver/pkg/model"
)

type AuthRepository interface {
	UpdatePasswordHash(ctx context.Context, id int, newHash string) error
}

type authRepository struct {
	db *gorm.DB
}

var ErrUserNotFound = errors.New("user not found")

func NewAuthRepository(db *gorm.DB) AuthRepository {
	return &authRepository{db: db}
}

var _ AuthRepository = (*authRepository)(nil)

func (r *authRepository) UpdatePasswordHash(ctx context.Context, id int, newHash string) error {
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
