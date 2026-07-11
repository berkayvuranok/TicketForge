package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/berkayvuranok/ticketforge/internal/domain"
	"github.com/berkayvuranok/ticketforge/internal/entity"
	"github.com/berkayvuranok/ticketforge/pkg/apperrors"
	"github.com/berkayvuranok/ticketforge/pkg/pagination"
	"gorm.io/gorm"
)

type eventRepository struct {
	baseRepository
}

func NewEventRepository(db *gorm.DB) domain.EventRepository {
	return &eventRepository{baseRepository: baseRepository{db: db}}
}

func (r *eventRepository) Create(ctx context.Context, event *entity.Event) error {
	return getDB(ctx, r.db).Create(event).Error
}

func (r *eventRepository) FindByID(ctx context.Context, id uuid.UUID) (*entity.Event, error) {
	var event entity.Event
	err := getDB(ctx, r.db).
		Preload("Category").
		Preload("TicketTypes").
		Preload("Venue").
		First(&event, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.ErrNotFound
		}
		return nil, err
	}
	return &event, nil
}

func (r *eventRepository) FindBySlug(ctx context.Context, slug string) (*entity.Event, error) {
	var event entity.Event
	err := getDB(ctx, r.db).
		Preload("Category").
		Preload("TicketTypes").
		Preload("Venue").
		First(&event, "slug = ?", slug).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.ErrNotFound
		}
		return nil, err
	}
	return &event, nil
}

func (r *eventRepository) Update(ctx context.Context, event *entity.Event) error {
	return getDB(ctx, r.db).Save(event).Error
}

func (r *eventRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return getDB(ctx, r.db).Delete(&entity.Event{}, "id = ?", id).Error
}

func (r *eventRepository) List(ctx context.Context, filters domain.EventFilters, params pagination.Params) ([]entity.Event, int64, error) {
	var events []entity.Event
	var total int64

	db := getDB(ctx, r.db).Model(&entity.Event{}).
		Preload("Category").
		Preload("Venue")

	if filters.OrganizationID != nil {
		db = db.Where("organization_id = ?", *filters.OrganizationID)
	}
	if filters.CategoryID != nil {
		db = db.Where("category_id = ?", *filters.CategoryID)
	}
	if filters.Status != nil {
		db = db.Where("status = ?", *filters.Status)
	}
	if filters.StartDateFrom != nil {
		db = db.Where("start_date >= ?", *filters.StartDateFrom)
	}
	if filters.StartDateTo != nil {
		db = db.Where("start_date <= ?", *filters.StartDateTo)
	}
	if filters.City != nil {
		db = db.Joins("JOIN venues ON venues.id = events.venue_id").
			Where("venues.city ILIKE ?", *filters.City)
	}

	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := params.Apply(db).Preload("TicketTypes").Find(&events).Error
	return events, total, err
}

func (r *eventRepository) Search(ctx context.Context, query string, params pagination.Params) ([]entity.Event, int64, error) {
	var events []entity.Event
	var total int64

	tsQuery := fmt.Sprintf("plainto_tsquery('english', '%s')", query)
	db := getDB(ctx, r.db).Model(&entity.Event{}).
		Preload("Category").
		Preload("Venue").
		Where("search_vector @@ "+tsQuery).
		Where("status = ?", entity.EventStatusPublished)

	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := params.Apply(db).Preload("TicketTypes").Find(&events).Error
	return events, total, err
}

type ticketTypeRepository struct {
	baseRepository
}

func NewTicketTypeRepository(db *gorm.DB) domain.TicketTypeRepository {
	return &ticketTypeRepository{baseRepository: baseRepository{db: db}}
}

func (r *ticketTypeRepository) Create(ctx context.Context, tt *entity.TicketType) error {
	return getDB(ctx, r.db).Create(tt).Error
}

func (r *ticketTypeRepository) FindByID(ctx context.Context, id uuid.UUID) (*entity.TicketType, error) {
	var tt entity.TicketType
	err := getDB(ctx, r.db).First(&tt, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.ErrNotFound
		}
		return nil, err
	}
	return &tt, nil
}

func (r *ticketTypeRepository) Update(ctx context.Context, tt *entity.TicketType) error {
	return getDB(ctx, r.db).Save(tt).Error
}

func (r *ticketTypeRepository) ListByEvent(ctx context.Context, eventID uuid.UUID) ([]entity.TicketType, error) {
	var types []entity.TicketType
	err := getDB(ctx, r.db).Where("event_id = ? AND is_active = true", eventID).Find(&types).Error
	return types, err
}

func (r *ticketTypeRepository) ReserveQuantity(ctx context.Context, id uuid.UUID, quantity int) error {
	result := getDB(ctx, r.db).Model(&entity.TicketType{}).
		Where("id = ? AND (quantity - sold_count) >= ?", id, quantity).
		Update("sold_count", gorm.Expr("sold_count + ?", quantity))
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return apperrors.ErrInsufficientSeats
	}
	return nil
}

func (r *ticketTypeRepository) ReleaseQuantity(ctx context.Context, id uuid.UUID, quantity int) error {
	return getDB(ctx, r.db).Model(&entity.TicketType{}).
		Where("id = ?", id).
		Update("sold_count", gorm.Expr("GREATEST(sold_count - ?, 0)", quantity)).Error
}

type reservationRepository struct {
	baseRepository
}

func NewReservationRepository(db *gorm.DB) domain.ReservationRepository {
	return &reservationRepository{baseRepository: baseRepository{db: db}}
}

func (r *reservationRepository) Create(ctx context.Context, res *entity.Reservation) error {
	return getDB(ctx, r.db).Create(res).Error
}

func (r *reservationRepository) FindByID(ctx context.Context, id uuid.UUID) (*entity.Reservation, error) {
	var res entity.Reservation
	err := getDB(ctx, r.db).Preload("TicketType").First(&res, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.ErrNotFound
		}
		return nil, err
	}
	return &res, nil
}

func (r *reservationRepository) Update(ctx context.Context, res *entity.Reservation) error {
	return getDB(ctx, r.db).Save(res).Error
}

func (r *reservationRepository) FindActiveByUserAndEvent(ctx context.Context, userID, eventID uuid.UUID) (*entity.Reservation, error) {
	var res entity.Reservation
	err := getDB(ctx, r.db).
		Where("user_id = ? AND event_id = ? AND status = ? AND expires_at > ?",
			userID, eventID, entity.ReservationStatusPending, time.Now()).
		First(&res).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &res, nil
}

func (r *reservationRepository) ExpirePending(ctx context.Context) (int64, error) {
	result := getDB(ctx, r.db).Model(&entity.Reservation{}).
		Where("status = ? AND expires_at <= ?", entity.ReservationStatusPending, time.Now()).
		Update("status", entity.ReservationStatusExpired)
	return result.RowsAffected, result.Error
}
