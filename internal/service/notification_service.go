package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/berkayvuranok/ticketforge/configs"
	"github.com/berkayvuranok/ticketforge/internal/domain"
	"github.com/berkayvuranok/ticketforge/internal/entity"
	"github.com/berkayvuranok/ticketforge/pkg/pagination"
	"go.uber.org/zap"
)

type NotificationService struct {
	notifRepo domain.NotificationRepository
	cfg       *configs.Config
	log       *zap.Logger
}

func NewNotificationService(notifRepo domain.NotificationRepository, cfg *configs.Config, log *zap.Logger) *NotificationService {
	return &NotificationService{notifRepo: notifRepo, cfg: cfg, log: log}
}

func (s *NotificationService) SendEmailVerification(ctx context.Context, user *entity.User, token string) error {
	msg := fmt.Sprintf("Verify your email: %s/verify?token=%s", s.cfg.App.Name, token)
	s.log.Info("email verification", zap.String("to", user.Email), zap.String("message", msg))

	return s.createInApp(ctx, user.ID, "Verify your email", "Please verify your email address to complete registration.")
}

func (s *NotificationService) SendPasswordReset(ctx context.Context, user *entity.User, token string) error {
	msg := fmt.Sprintf("Reset password: token=%s", token)
	s.log.Info("password reset email", zap.String("to", user.Email), zap.String("message", msg))

	return s.createInApp(ctx, user.ID, "Password reset requested", "Check your email for password reset instructions.")
}

func (s *NotificationService) SendOrderConfirmation(ctx context.Context, userID uuid.UUID, orderID string) error {
	return s.createInApp(ctx, userID, "Order confirmed", fmt.Sprintf("Your order %s has been confirmed.", orderID))
}

func (s *NotificationService) SendInviteEmail(ctx context.Context, email, token string) error {
	s.log.Info("organization invite", zap.String("to", email), zap.String("token", token))
	return nil
}

func (s *NotificationService) createInApp(ctx context.Context, userID uuid.UUID, title, message string) error {
	return s.notifRepo.Create(ctx, &entity.Notification{
		UserID:  userID,
		Type:    entity.NotificationTypeInApp,
		Title:   title,
		Message: message,
		Status:  entity.NotificationStatusSent,
	})
}

func (s *NotificationService) List(ctx context.Context, userID uuid.UUID, params pagination.Params) ([]entity.Notification, pagination.Meta, error) {
	notifications, total, err := s.notifRepo.ListByUser(ctx, userID, params)
	if err != nil {
		return nil, pagination.Meta{}, err
	}
	return notifications, pagination.NewMeta(params, total), nil
}

func (s *NotificationService) MarkAsRead(ctx context.Context, userID, notifID uuid.UUID) error {
	return s.notifRepo.MarkAsRead(ctx, notifID)
}

func (s *NotificationService) MarkAllAsRead(ctx context.Context, userID uuid.UUID) error {
	return s.notifRepo.MarkAllAsRead(ctx, userID)
}
