package repository

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"dragonfieldserver/pkg/model"
)

type RefreshTokenRepository interface {
	Create(ctx context.Context, userId int, tokenHash, family string, expiresAt time.Time) (*model.RefreshToken, error)
	FindByHash(ctx context.Context, hash string) (*model.RefreshToken, error)
	Revoke(ctx context.Context, id int) error
	RevokeFamily(ctx context.Context, family string) error
	Rotate(ctx context.Context, oldId int, newHash, newFamily string, newExpiresAt time.Time) (*model.RefreshToken, error)
}

type refreshTokenRepository struct {
	db *gorm.DB
}

func NewRefreshTokenRepository(db *gorm.DB) RefreshTokenRepository {
	return &refreshTokenRepository{db: db}
}

var _ RefreshTokenRepository = (*refreshTokenRepository)(nil)

func (r *refreshTokenRepository) Create(ctx context.Context, userId int, tokenHash, family string, expiresAt time.Time) (*model.RefreshToken, error) {
	if userId == 0 {
		return nil, Requiredf("user_id")
	}
	if tokenHash == "" {
		return nil, Requiredf("token_hash")
	}
	if family == "" {
		return nil, Requiredf("family")
	}
	if expiresAt.IsZero() {
		return nil, Requiredf("expires_at")
	}

	t := &model.RefreshToken{
		UserId:    userId,
		TokenHash: tokenHash,
		Family:    family,
		ExpiresAt: expiresAt,
	}
	if err := r.db.WithContext(ctx).Create(t).Error; err != nil {
		return nil, Wrap(err, "create refresh token")
	}
	return t, nil
}

func (r *refreshTokenRepository) FindByHash(ctx context.Context, hash string) (*model.RefreshToken, error) {
	if hash == "" {
		return nil, Requiredf("hash")
	}

	var t model.RefreshToken
	err := r.db.WithContext(ctx).Where("token_hash = ?", hash).First(&t).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, NotFoundf("refresh token")
	}
	if err != nil {
		return nil, Wrap(err, "find refresh token by hash")
	}
	return &t, nil
}

func (r *refreshTokenRepository) Revoke(ctx context.Context, id int) error {
	if id == 0 {
		return Requiredf("id")
	}

	res := r.db.WithContext(ctx).Model(&model.RefreshToken{}).
		Where("id = ? AND revoked_at IS NULL", id).
		Update("revoked_at", time.Now())
	if res.Error != nil {
		return Wrap(res.Error, "revoke refresh token %d", id)
	}
	if res.RowsAffected == 0 {
		return NotFoundf("active refresh token %d", id)
	}
	return nil
}

func (r *refreshTokenRepository) RevokeFamily(ctx context.Context, family string) error {
	if family == "" {
		return Requiredf("family")
	}

	res := r.db.WithContext(ctx).Model(&model.RefreshToken{}).
		Where("family = ? AND revoked_at IS NULL", family).
		Update("revoked_at", time.Now())
	if res.Error != nil {
		return Wrap(res.Error, "revoke refresh token family %q", family)
	}
	return nil
}

func (r *refreshTokenRepository) Rotate(ctx context.Context, oldId int, newHash, newFamily string, newExpiresAt time.Time) (*model.RefreshToken, error) {
	if oldId == 0 {
		return nil, Requiredf("old_id")
	}
	if newHash == "" {
		return nil, Requiredf("new_hash")
	}
	if newFamily == "" {
		return nil, Requiredf("new_family")
	}
	if newExpiresAt.IsZero() {
		return nil, Requiredf("new_expires_at")
	}

	var created *model.RefreshToken
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var old model.RefreshToken
		if err := tx.First(&old, oldId).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return NotFoundf("refresh token %d", oldId)
			}
			return Wrap(err, "load refresh token %d", oldId)
		}

		if old.RevokedAt != nil {
			return ErrRefreshTokenAlreadyRevoked
		}
		if old.ExpiresAt.Before(time.Now()) {
			return NotFoundf("active refresh token %d", oldId)
		}

		res := tx.Model(&model.RefreshToken{}).
			Where("id = ? AND revoked_at IS NULL", oldId).
			Update("revoked_at", time.Now())
		if res.Error != nil {
			return Wrap(res.Error, "revoke refresh token %d", oldId)
		}
		if res.RowsAffected == 0 {
			return ErrRefreshTokenAlreadyRevoked
		}

		created = &model.RefreshToken{
			UserId:    old.UserId,
			TokenHash: newHash,
			Family:    newFamily,
			ExpiresAt: newExpiresAt,
		}
		if err := tx.Create(created).Error; err != nil {
			return Wrap(err, "create rotated refresh token")
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return created, nil
}
