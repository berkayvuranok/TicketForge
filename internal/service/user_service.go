package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/berkayvuranok/ticketforge/internal/domain"
	"github.com/berkayvuranok/ticketforge/internal/dto"
	"github.com/berkayvuranok/ticketforge/internal/entity"
	"github.com/berkayvuranok/ticketforge/internal/mapper"
	"github.com/berkayvuranok/ticketforge/pkg/apperrors"
	"github.com/berkayvuranok/ticketforge/pkg/password"
	"github.com/berkayvuranok/ticketforge/pkg/pagination"
	"go.uber.org/zap"
)

type UserService struct {
	userRepo domain.UserRepository
	log      *zap.Logger
}

func NewUserService(userRepo domain.UserRepository, log *zap.Logger) *UserService {
	return &UserService{userRepo: userRepo, log: log}
}

func (s *UserService) GetProfile(ctx context.Context, userID uuid.UUID) (*dto.UserResponse, error) {
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	resp := mapper.UserToResponse(user)
	return &resp, nil
}

func (s *UserService) UpdateProfile(ctx context.Context, userID uuid.UUID, req dto.UpdateProfileRequest) (*dto.UserResponse, error) {
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	if req.FirstName != "" {
		user.FirstName = req.FirstName
	}
	if req.LastName != "" {
		user.LastName = req.LastName
	}
	if req.Phone != "" {
		user.Phone = &req.Phone
	}

	if err := s.userRepo.Update(ctx, user); err != nil {
		return nil, err
	}

	resp := mapper.UserToResponse(user)
	return &resp, nil
}

func (s *UserService) ChangePassword(ctx context.Context, userID uuid.UUID, req dto.ChangePasswordRequest) error {
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return err
	}

	if !password.Verify(req.CurrentPassword, user.PasswordHash) {
		return apperrors.Wrap(nil, apperrors.ErrBadRequest.StatusCode, "INVALID_PASSWORD", "Current password is incorrect")
	}

	hash, err := password.Hash(req.NewPassword)
	if err != nil {
		return err
	}

	user.PasswordHash = hash
	return s.userRepo.Update(ctx, user)
}

func (s *UserService) UpdateAvatar(ctx context.Context, userID uuid.UUID, avatarURL string) (*dto.UserResponse, error) {
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	user.AvatarURL = &avatarURL
	if err := s.userRepo.Update(ctx, user); err != nil {
		return nil, err
	}

	resp := mapper.UserToResponse(user)
	return &resp, nil
}

type OrganizationService struct {
	orgRepo  domain.OrganizationRepository
	userRepo domain.UserRepository
	notifSvc *NotificationService
	log      *zap.Logger
}

func NewOrganizationService(
	orgRepo domain.OrganizationRepository,
	userRepo domain.UserRepository,
	notifSvc *NotificationService,
	log *zap.Logger,
) *OrganizationService {
	return &OrganizationService{orgRepo: orgRepo, userRepo: userRepo, notifSvc: notifSvc, log: log}
}

func (s *OrganizationService) Create(ctx context.Context, ownerID uuid.UUID, req dto.CreateOrganizationRequest) (map[string]interface{}, error) {
	if _, err := s.orgRepo.FindBySlug(ctx, req.Slug); err == nil {
		return nil, apperrors.Wrap(nil, apperrors.ErrConflict.StatusCode, "SLUG_EXISTS", "Organization slug already exists")
	}

	org := &entity.Organization{
		Name:    req.Name,
		Slug:    req.Slug,
		OwnerID: ownerID,
		Status:  entity.OrgStatusActive,
	}
	if req.Description != "" {
		org.Description = &req.Description
	}

	if err := s.orgRepo.Create(ctx, org); err != nil {
		return nil, err
	}

	member := &entity.OrganizationMember{
		OrganizationID: org.ID,
		UserID:         ownerID,
		Role:           entity.OrgRoleOwner,
		Accepted:       true,
	}
	if err := s.orgRepo.AddMember(ctx, member); err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"id":       org.ID.String(),
		"name":     org.Name,
		"slug":     org.Slug,
		"owner_id": org.OwnerID.String(),
		"status":   org.Status,
	}, nil
}

func (s *OrganizationService) InviteMember(ctx context.Context, orgID, inviterID uuid.UUID, req dto.InviteMemberRequest) error {
	member, err := s.orgRepo.FindMember(ctx, orgID, inviterID)
	if err != nil || (member.Role != entity.OrgRoleOwner && member.Role != entity.OrgRoleAdmin) {
		return apperrors.ErrForbidden
	}

	role := entity.OrgRole(req.Role)
	invite := &entity.OrganizationInvite{
		OrganizationID: orgID,
		Email:          req.Email,
		Role:           role,
		Token:          uuid.New().String(),
		InvitedBy:      inviterID,
		ExpiresAt:      time.Now().Add(7 * 24 * time.Hour),
	}

	if err := s.orgRepo.CreateInvite(ctx, invite); err != nil {
		return err
	}

	return s.notifSvc.SendInviteEmail(ctx, req.Email, invite.Token)
}

func (s *OrganizationService) List(ctx context.Context, userID uuid.UUID, params pagination.Params) ([]map[string]interface{}, pagination.Meta, error) {
	orgs, total, err := s.orgRepo.ListByUser(ctx, userID, params)
	if err != nil {
		return nil, pagination.Meta{}, err
	}

	result := make([]map[string]interface{}, len(orgs))
	for i, org := range orgs {
		result[i] = map[string]interface{}{
			"id":   org.ID.String(),
			"name": org.Name,
			"slug": org.Slug,
		}
	}

	return result, pagination.NewMeta(params, total), nil
}

type VenueService struct {
	venueRepo domain.VenueRepository
	orgRepo   domain.OrganizationRepository
	log       *zap.Logger
}

func NewVenueService(venueRepo domain.VenueRepository, orgRepo domain.OrganizationRepository, log *zap.Logger) *VenueService {
	return &VenueService{venueRepo: venueRepo, orgRepo: orgRepo, log: log}
}

func (s *VenueService) Create(ctx context.Context, orgID, userID uuid.UUID, req dto.CreateVenueRequest) (map[string]interface{}, error) {
	if _, err := s.orgRepo.FindMember(ctx, orgID, userID); err != nil {
		return nil, apperrors.ErrForbidden
	}

	venue := &entity.Venue{
		OrganizationID: orgID,
		Name:           req.Name,
		Capacity:       req.Capacity,
		AddressLine1:   req.AddressLine1,
		City:           req.City,
		Country:        req.Country,
		PostalCode:     req.PostalCode,
		Status:         entity.VenueStatusActive,
		Latitude:       req.Latitude,
		Longitude:      req.Longitude,
	}
	if req.Description != "" {
		venue.Description = &req.Description
	}
	if req.AddressLine2 != "" {
		venue.AddressLine2 = &req.AddressLine2
	}
	if req.State != "" {
		venue.State = &req.State
	}

	if err := s.venueRepo.Create(ctx, venue); err != nil {
		return nil, err
	}

	return mapper.VenueToResponse(venue), nil
}

func (s *VenueService) GetByID(ctx context.Context, id uuid.UUID) (map[string]interface{}, error) {
	venue, err := s.venueRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return mapper.VenueToResponse(venue), nil
}

func (s *VenueService) List(ctx context.Context, orgID uuid.UUID, params pagination.Params) ([]map[string]interface{}, pagination.Meta, error) {
	venues, total, err := s.venueRepo.ListByOrganization(ctx, orgID, params)
	if err != nil {
		return nil, pagination.Meta{}, err
	}

	result := make([]map[string]interface{}, len(venues))
	for i := range venues {
		result[i] = mapper.VenueToResponse(&venues[i])
	}

	return result, pagination.NewMeta(params, total), nil
}

func (s *VenueService) AddImage(ctx context.Context, venueID uuid.UUID, url string, isPrimary bool) error {
	return s.venueRepo.AddImage(ctx, &entity.VenueImage{
		VenueID:   venueID,
		URL:       url,
		IsPrimary: isPrimary,
	})
}

func formatOrderNumber() string {
	return fmt.Sprintf("TF-%s", uuid.New().String()[:8])
}
