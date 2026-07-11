package service

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/berkayvuranok/ticketforge/configs"
	"github.com/berkayvuranok/ticketforge/internal/domain"
	"github.com/berkayvuranok/ticketforge/internal/dto"
	"github.com/berkayvuranok/ticketforge/internal/entity"
	"github.com/berkayvuranok/ticketforge/internal/mapper"
	"github.com/berkayvuranok/ticketforge/pkg/apperrors"
	"github.com/berkayvuranok/ticketforge/pkg/pagination"
	"go.uber.org/zap"
)

type EventService struct {
	eventRepo      domain.EventRepository
	ticketTypeRepo domain.TicketTypeRepository
	orgRepo        domain.OrganizationRepository
	venueRepo      domain.VenueRepository
	categoryRepo   domain.CategoryRepository
	auditRepo      domain.AuditLogRepository
	cfg            *configs.Config
	log            *zap.Logger
}

func NewEventService(
	eventRepo domain.EventRepository,
	ticketTypeRepo domain.TicketTypeRepository,
	orgRepo domain.OrganizationRepository,
	venueRepo domain.VenueRepository,
	categoryRepo domain.CategoryRepository,
	auditRepo domain.AuditLogRepository,
	cfg *configs.Config,
	log *zap.Logger,
) *EventService {
	return &EventService{
		eventRepo:      eventRepo,
		ticketTypeRepo: ticketTypeRepo,
		orgRepo:        orgRepo,
		venueRepo:      venueRepo,
		categoryRepo:   categoryRepo,
		auditRepo:      auditRepo,
		cfg:            cfg,
		log:            log,
	}
}

func (s *EventService) Create(ctx context.Context, orgID, organizerID uuid.UUID, req dto.CreateEventRequest) (map[string]interface{}, error) {
	if _, err := s.orgRepo.FindMember(ctx, orgID, organizerID); err != nil {
		return nil, apperrors.ErrForbidden
	}

	venueID, err := uuid.Parse(req.VenueID)
	if err != nil {
		return nil, apperrors.ErrBadRequest
	}

	venue, err := s.venueRepo.FindByID(ctx, venueID)
	if err != nil || venue.OrganizationID != orgID {
		return nil, apperrors.ErrBadRequest
	}

	startDate, err := time.Parse(time.RFC3339, req.StartDate)
	if err != nil {
		return nil, apperrors.Wrap(err, apperrors.ErrBadRequest.StatusCode, "INVALID_DATE", "Invalid start_date format")
	}
	endDate, err := time.Parse(time.RFC3339, req.EndDate)
	if err != nil {
		return nil, apperrors.Wrap(err, apperrors.ErrBadRequest.StatusCode, "INVALID_DATE", "Invalid end_date format")
	}

	event := &entity.Event{
		OrganizationID: orgID,
		VenueID:        venueID,
		OrganizerID:    organizerID,
		Title:          req.Title,
		Slug:           req.Slug,
		Description:    req.Description,
		Capacity:       req.Capacity,
		StartDate:      startDate,
		EndDate:        endDate,
		Status:         entity.EventStatusDraft,
	}
	if req.BannerURL != "" {
		event.BannerURL = &req.BannerURL
	}
	if req.CategoryID != "" {
		catID, err := uuid.Parse(req.CategoryID)
		if err == nil {
			event.CategoryID = &catID
		}
	}

	if err := s.eventRepo.Create(ctx, event); err != nil {
		return nil, err
	}

	return mapper.EventToResponse(event), nil
}

func (s *EventService) Update(ctx context.Context, eventID, userID uuid.UUID, req dto.UpdateEventRequest) (map[string]interface{}, error) {
	event, err := s.eventRepo.FindByID(ctx, eventID)
	if err != nil {
		return nil, err
	}

	if _, err := s.orgRepo.FindMember(ctx, event.OrganizationID, userID); err != nil {
		return nil, apperrors.ErrForbidden
	}

	if req.Title != nil {
		event.Title = *req.Title
	}
	if req.Description != nil {
		event.Description = *req.Description
	}
	if req.Capacity != nil {
		event.Capacity = *req.Capacity
	}
	if req.StartDate != nil {
		t, err := time.Parse(time.RFC3339, *req.StartDate)
		if err != nil {
			return nil, apperrors.ErrBadRequest
		}
		event.StartDate = t
	}
	if req.EndDate != nil {
		t, err := time.Parse(time.RFC3339, *req.EndDate)
		if err != nil {
			return nil, apperrors.ErrBadRequest
		}
		event.EndDate = t
	}
	if req.BannerURL != nil {
		event.BannerURL = req.BannerURL
	}

	if err := s.eventRepo.Update(ctx, event); err != nil {
		return nil, err
	}

	return mapper.EventToResponse(event), nil
}

func (s *EventService) Publish(ctx context.Context, eventID, userID uuid.UUID) (map[string]interface{}, error) {
	event, err := s.eventRepo.FindByID(ctx, eventID)
	if err != nil {
		return nil, err
	}

	if _, err := s.orgRepo.FindMember(ctx, event.OrganizationID, userID); err != nil {
		return nil, apperrors.ErrForbidden
	}

	types, err := s.ticketTypeRepo.ListByEvent(ctx, eventID)
	if err != nil || len(types) == 0 {
		return nil, apperrors.Wrap(nil, apperrors.ErrBadRequest.StatusCode, "NO_TICKETS", "Event must have at least one ticket type")
	}

	now := time.Now()
	event.Status = entity.EventStatusPublished
	event.PublishedAt = &now

	if err := s.eventRepo.Update(ctx, event); err != nil {
		return nil, err
	}

	return mapper.EventToResponse(event), nil
}

func (s *EventService) Cancel(ctx context.Context, eventID, userID uuid.UUID) (map[string]interface{}, error) {
	event, err := s.eventRepo.FindByID(ctx, eventID)
	if err != nil {
		return nil, err
	}

	if _, err := s.orgRepo.FindMember(ctx, event.OrganizationID, userID); err != nil {
		return nil, apperrors.ErrForbidden
	}

	now := time.Now()
	event.Status = entity.EventStatusCancelled
	event.CancelledAt = &now

	if err := s.eventRepo.Update(ctx, event); err != nil {
		return nil, err
	}

	return mapper.EventToResponse(event), nil
}

func (s *EventService) GetByID(ctx context.Context, id uuid.UUID) (map[string]interface{}, error) {
	event, err := s.eventRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return mapper.EventToResponse(event), nil
}

func (s *EventService) List(ctx context.Context, filters domain.EventFilters, params pagination.Params) ([]map[string]interface{}, pagination.Meta, error) {
	events, total, err := s.eventRepo.List(ctx, filters, params)
	if err != nil {
		return nil, pagination.Meta{}, err
	}

	result := make([]map[string]interface{}, len(events))
	for i := range events {
		result[i] = mapper.EventToResponse(&events[i])
	}

	return result, pagination.NewMeta(params, total), nil
}

func (s *EventService) Search(ctx context.Context, query string, params pagination.Params) ([]map[string]interface{}, pagination.Meta, error) {
	events, total, err := s.eventRepo.Search(ctx, query, params)
	if err != nil {
		return nil, pagination.Meta{}, err
	}

	result := make([]map[string]interface{}, len(events))
	for i := range events {
		result[i] = mapper.EventToResponse(&events[i])
	}

	return result, pagination.NewMeta(params, total), nil
}

func (s *EventService) CreateTicketType(ctx context.Context, eventID, userID uuid.UUID, req dto.CreateTicketTypeRequest) (map[string]interface{}, error) {
	event, err := s.eventRepo.FindByID(ctx, eventID)
	if err != nil {
		return nil, err
	}

	if _, err := s.orgRepo.FindMember(ctx, event.OrganizationID, userID); err != nil {
		return nil, apperrors.ErrForbidden
	}

	currency := req.Currency
	if currency == "" {
		currency = "USD"
	}

	tt := &entity.TicketType{
		EventID:     eventID,
		Name:        req.Name,
		Kind:        entity.TicketTypeKind(req.Kind),
		Price:       req.Price,
		Currency:    currency,
		Quantity:    req.Quantity,
		MaxPerOrder: req.MaxPerOrder,
		IsActive:    true,
	}
	if req.Description != "" {
		tt.Description = &req.Description
	}
	if req.MaxPerOrder == 0 {
		tt.MaxPerOrder = 10
	}

	if err := s.ticketTypeRepo.Create(ctx, tt); err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"id":         tt.ID.String(),
		"event_id":   tt.EventID.String(),
		"name":       tt.Name,
		"kind":       tt.Kind,
		"price":      tt.Price,
		"quantity":   tt.Quantity,
		"sold_count": tt.SoldCount,
	}, nil
}

func (s *EventService) ListCategories(ctx context.Context) ([]entity.Category, error) {
	return s.categoryRepo.List(ctx)
}
