package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/berkayvuranok/ticketforge/internal/domain"
	"github.com/berkayvuranok/ticketforge/internal/entity"
	"github.com/berkayvuranok/ticketforge/pkg/apperrors"
	"github.com/berkayvuranok/ticketforge/pkg/pagination"
	"gorm.io/gorm"
)

type organizationRepository struct {
	baseRepository
}

func NewOrganizationRepository(db *gorm.DB) domain.OrganizationRepository {
	return &organizationRepository{baseRepository: baseRepository{db: db}}
}

func (r *organizationRepository) Create(ctx context.Context, org *entity.Organization) error {
	return getDB(ctx, r.db).Create(org).Error
}

func (r *organizationRepository) FindByID(ctx context.Context, id uuid.UUID) (*entity.Organization, error) {
	var org entity.Organization
	err := getDB(ctx, r.db).Preload("Members.User").First(&org, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.ErrNotFound
		}
		return nil, err
	}
	return &org, nil
}

func (r *organizationRepository) FindBySlug(ctx context.Context, slug string) (*entity.Organization, error) {
	var org entity.Organization
	err := getDB(ctx, r.db).First(&org, "slug = ?", slug).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.ErrNotFound
		}
		return nil, err
	}
	return &org, nil
}

func (r *organizationRepository) Update(ctx context.Context, org *entity.Organization) error {
	return getDB(ctx, r.db).Save(org).Error
}

func (r *organizationRepository) ListByUser(ctx context.Context, userID uuid.UUID, params pagination.Params) ([]entity.Organization, int64, error) {
	var orgs []entity.Organization
	var total int64

	db := getDB(ctx, r.db).Model(&entity.Organization{}).
		Joins("JOIN organization_members ON organization_members.organization_id = organizations.id").
		Where("organization_members.user_id = ? AND organization_members.accepted = true", userID)

	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := params.Apply(db).Find(&orgs).Error
	return orgs, total, err
}

func (r *organizationRepository) AddMember(ctx context.Context, member *entity.OrganizationMember) error {
	return getDB(ctx, r.db).Create(member).Error
}

func (r *organizationRepository) FindMember(ctx context.Context, orgID, userID uuid.UUID) (*entity.OrganizationMember, error) {
	var member entity.OrganizationMember
	err := getDB(ctx, r.db).Where("organization_id = ? AND user_id = ?", orgID, userID).First(&member).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.ErrNotFound
		}
		return nil, err
	}
	return &member, nil
}

func (r *organizationRepository) CreateInvite(ctx context.Context, invite *entity.OrganizationInvite) error {
	return getDB(ctx, r.db).Create(invite).Error
}

func (r *organizationRepository) FindInviteByToken(ctx context.Context, token string) (*entity.OrganizationInvite, error) {
	var invite entity.OrganizationInvite
	err := getDB(ctx, r.db).Where("token = ? AND accepted = false", token).First(&invite).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.ErrNotFound
		}
		return nil, err
	}
	return &invite, nil
}

type venueRepository struct {
	baseRepository
}

func NewVenueRepository(db *gorm.DB) domain.VenueRepository {
	return &venueRepository{baseRepository: baseRepository{db: db}}
}

func (r *venueRepository) Create(ctx context.Context, venue *entity.Venue) error {
	return getDB(ctx, r.db).Create(venue).Error
}

func (r *venueRepository) FindByID(ctx context.Context, id uuid.UUID) (*entity.Venue, error) {
	var venue entity.Venue
	err := getDB(ctx, r.db).Preload("Images").First(&venue, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.ErrNotFound
		}
		return nil, err
	}
	return &venue, nil
}

func (r *venueRepository) Update(ctx context.Context, venue *entity.Venue) error {
	return getDB(ctx, r.db).Save(venue).Error
}

func (r *venueRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return getDB(ctx, r.db).Delete(&entity.Venue{}, "id = ?", id).Error
}

func (r *venueRepository) ListByOrganization(ctx context.Context, orgID uuid.UUID, params pagination.Params) ([]entity.Venue, int64, error) {
	var venues []entity.Venue
	var total int64

	db := getDB(ctx, r.db).Model(&entity.Venue{}).Where("organization_id = ?", orgID)
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := params.Apply(db).Preload("Images").Find(&venues).Error
	return venues, total, err
}

func (r *venueRepository) AddImage(ctx context.Context, image *entity.VenueImage) error {
	return getDB(ctx, r.db).Create(image).Error
}

type categoryRepository struct {
	baseRepository
}

func NewCategoryRepository(db *gorm.DB) domain.CategoryRepository {
	return &categoryRepository{baseRepository: baseRepository{db: db}}
}

func (r *categoryRepository) List(ctx context.Context) ([]entity.Category, error) {
	var categories []entity.Category
	err := getDB(ctx, r.db).Find(&categories).Error
	return categories, err
}

func (r *categoryRepository) FindByID(ctx context.Context, id uuid.UUID) (*entity.Category, error) {
	var category entity.Category
	err := getDB(ctx, r.db).First(&category, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.ErrNotFound
		}
		return nil, err
	}
	return &category, nil
}
