package repository

import (
	"context"
	"errors"
	"time"

	"dragonfieldserver/pkg/model"
	"gorm.io/gorm"
)

type RefreshTokenRepository interface {
	Create(ctx context.Context, userId int, tokenHash, family string, expiresAt time.Time) (*model.RefreshToken, error)
	FindByHash(ctx context.Context, hash string) (*model.RefreshToken, error)
	Revoke(ctx context.Context, id int) error
	RevokeFamily(ctx context.Context, family string) error
	Rotate(ctx context.Context, oldId int, newHash, newFamily string, newExpiresAt time.Time) (*model.RefreshToken, error)
}

var ErrRefreshTokenNotFound = errors.New("refresh token not found")

type refreshTokenRepository struct {
	db *gorm.DB
}

func NewRefreshTokenRepository(db *gorm.DB) RefreshTokenRepository {
	return &refreshTokenRepository{db: db}
}

func (r *refreshTokenRepository) Create(ctx context.Context, userId int, tokenHash, family string, expiresAt time.Time) (*model.RefreshToken, error) {
	t := &model.RefreshToken{
		UserId:    userId,
		TokenHash: tokenHash,
		Family:    family,
		ExpiresAt: expiresAt,
	}
	if err := r.db.WithContext(ctx).Create(t).Error; err != nil {
		return nil, err
	}
	return t, nil
}

func (r *refreshTokenRepository) FindByHash(ctx context.Context, hash string) (*model.RefreshToken, error) {
	var t model.RefreshToken
	err := r.db.WithContext(ctx).Where("token_hash = ?", hash).First(&t).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrRefreshTokenNotFound
	}
	return &t, err
}

func (r *refreshTokenRepository) Revoke(ctx context.Context, id int) error {
	now := time.Now()
	return r.db.WithContext(ctx).Model(&model.RefreshToken{}).
		Where("id = ?", id).
		Update("revoked_at", now).Error
}

func (r *refreshTokenRepository) RevokeFamily(ctx context.Context, family string) error {
	now := time.Now()
	return r.db.WithContext(ctx).Model(&model.RefreshToken{}).
		Where("family = ? AND revoked_at IS NULL", family).
		Update("revoked_at", now).Error
}

// Rotate атомарно отзывает старый токен и создаёт новый.
func (r *refreshTokenRepository) Rotate(ctx context.Context, oldId int, newHash, newFamily string, newExpiresAt time.Time) (*model.RefreshToken, error) {
	var created *model.RefreshToken
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// отзываем старый
		if err := tx.Model(&model.RefreshToken{}).
			Where("id = ? AND revoked_at IS NULL", oldId).
			Update("revoked_at", time.Now()).Error; err != nil {
			return err
		}
		// создаём новый в той же семье
		created = &model.RefreshToken{
			UserId:    0, // заполним ниже, если нужно
			TokenHash: newHash,
			Family:    newFamily,
			ExpiresAt: newExpiresAt,
		}
		return tx.Create(created).Error
	})
	return created, err
}
