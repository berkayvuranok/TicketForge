package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/berkayvuranok/ticketforge/internal/domain"
	"github.com/berkayvuranok/ticketforge/internal/entity"
	"github.com/berkayvuranok/ticketforge/pkg/apperrors"
	"gorm.io/gorm"
)

type refreshTokenRepository struct {
	baseRepository
}

func NewRefreshTokenRepository(db *gorm.DB) domain.RefreshTokenRepository {
	return &refreshTokenRepository{baseRepository: baseRepository{db: db}}
}

func (r *refreshTokenRepository) Create(ctx context.Context, token *entity.RefreshToken) error {
	return getDB(ctx, r.db).Create(token).Error
}

func (r *refreshTokenRepository) FindByHash(ctx context.Context, hash string) (*entity.RefreshToken, error) {
	var token entity.RefreshToken
	err := getDB(ctx, r.db).Where("token_hash = ? AND revoked = false AND expires_at > ?", hash, time.Now()).
		First(&token).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.ErrTokenInvalid
		}
		return nil, err
	}
	return &token, nil
}

func (r *refreshTokenRepository) Revoke(ctx context.Context, id uuid.UUID) error {
	return getDB(ctx, r.db).Model(&entity.RefreshToken{}).Where("id = ?", id).Update("revoked", true).Error
}

func (r *refreshTokenRepository) RevokeAllForUser(ctx context.Context, userID uuid.UUID) error {
	return getDB(ctx, r.db).Model(&entity.RefreshToken{}).Where("user_id = ?", userID).Update("revoked", true).Error
}

type emailVerificationRepository struct {
	baseRepository
}

func NewEmailVerificationRepository(db *gorm.DB) domain.EmailVerificationRepository {
	return &emailVerificationRepository{baseRepository: baseRepository{db: db}}
}

func (r *emailVerificationRepository) Create(ctx context.Context, token *entity.EmailVerificationToken) error {
	return getDB(ctx, r.db).Create(token).Error
}

func (r *emailVerificationRepository) FindByToken(ctx context.Context, tokenStr string) (*entity.EmailVerificationToken, error) {
	var token entity.EmailVerificationToken
	err := getDB(ctx, r.db).Where("token = ? AND used = false AND expires_at > ?", tokenStr, time.Now()).
		First(&token).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.ErrTokenInvalid
		}
		return nil, err
	}
	return &token, nil
}

func (r *emailVerificationRepository) MarkUsed(ctx context.Context, id uuid.UUID) error {
	return getDB(ctx, r.db).Model(&entity.EmailVerificationToken{}).Where("id = ?", id).Update("used", true).Error
}

type passwordResetRepository struct {
	baseRepository
}

func NewPasswordResetRepository(db *gorm.DB) domain.PasswordResetRepository {
	return &passwordResetRepository{baseRepository: baseRepository{db: db}}
}

func (r *passwordResetRepository) Create(ctx context.Context, token *entity.PasswordResetToken) error {
	return getDB(ctx, r.db).Create(token).Error
}

func (r *passwordResetRepository) FindByToken(ctx context.Context, tokenStr string) (*entity.PasswordResetToken, error) {
	var token entity.PasswordResetToken
	err := getDB(ctx, r.db).Where("token = ? AND used = false AND expires_at > ?", tokenStr, time.Now()).
		First(&token).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.ErrTokenInvalid
		}
		return nil, err
	}
	return &token, nil
}

func (r *passwordResetRepository) MarkUsed(ctx context.Context, id uuid.UUID) error {
	return getDB(ctx, r.db).Model(&entity.PasswordResetToken{}).Where("id = ?", id).Update("used", true).Error
}
