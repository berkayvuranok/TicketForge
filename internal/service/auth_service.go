package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"time"

	"github.com/google/uuid"
	"github.com/berkayvuranok/ticketforge/configs"
	"github.com/berkayvuranok/ticketforge/internal/domain"
	"github.com/berkayvuranok/ticketforge/internal/dto"
	"github.com/berkayvuranok/ticketforge/internal/entity"
	"github.com/berkayvuranok/ticketforge/internal/mapper"
	"github.com/berkayvuranok/ticketforge/pkg/apperrors"
	jwtPkg "github.com/berkayvuranok/ticketforge/pkg/jwt"
	"github.com/berkayvuranok/ticketforge/pkg/password"
	"go.uber.org/zap"
)

type AuthService struct {
	userRepo       domain.UserRepository
	refreshRepo    domain.RefreshTokenRepository
	emailVerifRepo domain.EmailVerificationRepository
	passwordRepo   domain.PasswordResetRepository
	activityRepo   domain.ActivityLogRepository
	notifService   *NotificationService
	jwtManager     *jwtPkg.Manager
	cfg            *configs.Config
	log            *zap.Logger
}

func NewAuthService(
	userRepo domain.UserRepository,
	refreshRepo domain.RefreshTokenRepository,
	emailVerifRepo domain.EmailVerificationRepository,
	passwordRepo domain.PasswordResetRepository,
	activityRepo domain.ActivityLogRepository,
	notifService *NotificationService,
	jwtManager *jwtPkg.Manager,
	cfg *configs.Config,
	log *zap.Logger,
) *AuthService {
	return &AuthService{
		userRepo:       userRepo,
		refreshRepo:    refreshRepo,
		emailVerifRepo: emailVerifRepo,
		passwordRepo:   passwordRepo,
		activityRepo:   activityRepo,
		notifService:   notifService,
		jwtManager:     jwtManager,
		cfg:            cfg,
		log:            log,
	}
}

func (s *AuthService) Register(ctx context.Context, req dto.RegisterRequest) (*dto.AuthResponse, error) {
	if _, err := s.userRepo.FindByEmail(ctx, req.Email); err == nil {
		return nil, apperrors.Wrap(nil, apperrors.ErrConflict.StatusCode, "EMAIL_EXISTS", "Email already registered")
	}

	hash, err := password.Hash(req.Password)
	if err != nil {
		return nil, apperrors.Wrap(err, apperrors.ErrInternal.StatusCode, "HASH_ERROR", "Failed to hash password")
	}

	user := &entity.User{
		Email:        req.Email,
		PasswordHash: hash,
		FirstName:    req.FirstName,
		LastName:     req.LastName,
		Role:         entity.RoleUser,
		Status:       entity.UserStatusActive,
	}
	if req.Phone != "" {
		user.Phone = &req.Phone
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	token := uuid.New().String()
	if err := s.emailVerifRepo.Create(ctx, &entity.EmailVerificationToken{
		UserID:    user.ID,
		Token:     token,
		ExpiresAt: time.Now().Add(24 * time.Hour),
	}); err != nil {
		s.log.Warn("failed to create email verification token", zap.Error(err))
	}

	_ = s.notifService.SendEmailVerification(ctx, user, token)
	s.logActivity(ctx, &user.ID, entity.ActivityActionCreate, "user", &user.ID)

	return s.buildAuthResponse(ctx, user, "", "")
}

func (s *AuthService) Login(ctx context.Context, req dto.LoginRequest, userAgent, ip string) (*dto.AuthResponse, error) {
	user, err := s.userRepo.FindByEmail(ctx, req.Email)
	if err != nil {
		return nil, apperrors.ErrInvalidCredentials
	}

	if !password.Verify(req.Password, user.PasswordHash) {
		return nil, apperrors.ErrInvalidCredentials
	}

	if user.Status == entity.UserStatusBanned {
		return nil, apperrors.ErrForbidden
	}

	now := time.Now()
	user.LastLoginAt = &now
	_ = s.userRepo.Update(ctx, user)

	s.logActivity(ctx, &user.ID, entity.ActivityActionLogin, "user", &user.ID)
	return s.buildAuthResponse(ctx, user, userAgent, ip)
}

func (s *AuthService) Logout(ctx context.Context, userID uuid.UUID, refreshToken string) error {
	if refreshToken != "" {
		hash := hashToken(refreshToken)
		if token, err := s.refreshRepo.FindByHash(ctx, hash); err == nil {
			_ = s.refreshRepo.Revoke(ctx, token.ID)
		}
	} else {
		_ = s.refreshRepo.RevokeAllForUser(ctx, userID)
	}
	s.logActivity(ctx, &userID, entity.ActivityActionLogout, "user", &userID)
	return nil
}

func (s *AuthService) RefreshToken(ctx context.Context, refreshToken, userAgent, ip string) (*dto.AuthResponse, error) {
	claims, err := s.jwtManager.ValidateRefreshToken(refreshToken)
	if err != nil {
		return nil, apperrors.ErrTokenInvalid
	}

	hash := hashToken(refreshToken)
	stored, err := s.refreshRepo.FindByHash(ctx, hash)
	if err != nil {
		return nil, apperrors.ErrTokenInvalid
	}

	user, err := s.userRepo.FindByID(ctx, claims.UserID)
	if err != nil {
		return nil, err
	}

	_ = s.refreshRepo.Revoke(ctx, stored.ID)
	return s.buildAuthResponse(ctx, user, userAgent, ip)
}

func (s *AuthService) VerifyEmail(ctx context.Context, token string) error {
	verifToken, err := s.emailVerifRepo.FindByToken(ctx, token)
	if err != nil {
		return err
	}

	user, err := s.userRepo.FindByID(ctx, verifToken.UserID)
	if err != nil {
		return err
	}

	now := time.Now()
	user.EmailVerified = true
	user.EmailVerifiedAt = &now
	if err := s.userRepo.Update(ctx, user); err != nil {
		return err
	}

	return s.emailVerifRepo.MarkUsed(ctx, verifToken.ID)
}

func (s *AuthService) ForgotPassword(ctx context.Context, email string) error {
	user, err := s.userRepo.FindByEmail(ctx, email)
	if err != nil {
		// Don't reveal whether email exists
		return nil
	}

	token := uuid.New().String()
	if err := s.passwordRepo.Create(ctx, &entity.PasswordResetToken{
		UserID:    user.ID,
		Token:     token,
		ExpiresAt: time.Now().Add(time.Hour),
	}); err != nil {
		return err
	}

	return s.notifService.SendPasswordReset(ctx, user, token)
}

func (s *AuthService) ResetPassword(ctx context.Context, token, newPassword string) error {
	resetToken, err := s.passwordRepo.FindByToken(ctx, token)
	if err != nil {
		return err
	}

	user, err := s.userRepo.FindByID(ctx, resetToken.UserID)
	if err != nil {
		return err
	}

	hash, err := password.Hash(newPassword)
	if err != nil {
		return err
	}

	user.PasswordHash = hash
	if err := s.userRepo.Update(ctx, user); err != nil {
		return err
	}

	_ = s.refreshRepo.RevokeAllForUser(ctx, user.ID)
	return s.passwordRepo.MarkUsed(ctx, resetToken.ID)
}

func (s *AuthService) buildAuthResponse(ctx context.Context, user *entity.User, userAgent, ip string) (*dto.AuthResponse, error) {
	tokens, err := s.jwtManager.GenerateTokenPair(user.ID, user.Email, string(user.Role), nil)
	if err != nil {
		return nil, err
	}

	refreshToken := &entity.RefreshToken{
		UserID:    user.ID,
		TokenHash: hashToken(tokens.RefreshToken),
		ExpiresAt: time.Now().Add(s.jwtManager.RefreshExpiry()),
	}
	if userAgent != "" {
		refreshToken.UserAgent = &userAgent
	}
	if ip != "" {
		refreshToken.IPAddress = &ip
	}

	if err := s.refreshRepo.Create(ctx, refreshToken); err != nil {
		return nil, err
	}

	return &dto.AuthResponse{
		User:         mapper.UserToResponse(user),
		AccessToken:  tokens.AccessToken,
		RefreshToken: tokens.RefreshToken,
		ExpiresAt:    tokens.ExpiresAt.Format(time.RFC3339),
	}, nil
}

func (s *AuthService) logActivity(ctx context.Context, userID *uuid.UUID, action entity.ActivityAction, resource string, resourceID *uuid.UUID) {
	_ = s.activityRepo.Create(ctx, &entity.ActivityLog{
		UserID:     userID,
		Action:     action,
		Resource:   resource,
		ResourceID: resourceID,
	})
}

func hashToken(token string) string {
	h := sha256.Sum256([]byte(token))
	return hex.EncodeToString(h[:])
}
