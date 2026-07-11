package service

import (
	"context"
	"encoding/base64"
	"fmt"
	"time"

	"github.com/google/uuid"
	qrcode "github.com/skip2/go-qrcode"
	"github.com/berkayvuranok/ticketforge/configs"
	"github.com/berkayvuranok/ticketforge/internal/domain"
	"github.com/berkayvuranok/ticketforge/internal/dto"
	"github.com/berkayvuranok/ticketforge/internal/entity"
	"github.com/berkayvuranok/ticketforge/internal/mapper"
	"github.com/berkayvuranok/ticketforge/pkg/apperrors"
	"github.com/berkayvuranok/ticketforge/pkg/pagination"
	"go.uber.org/zap"
)

type ReservationService struct {
	reservationRepo domain.ReservationRepository
	ticketTypeRepo  domain.TicketTypeRepository
	eventRepo       domain.EventRepository
	uow             domain.UnitOfWork
	cfg             *configs.Config
	log             *zap.Logger
}

func NewReservationService(
	reservationRepo domain.ReservationRepository,
	ticketTypeRepo domain.TicketTypeRepository,
	eventRepo domain.EventRepository,
	uow domain.UnitOfWork,
	cfg *configs.Config,
	log *zap.Logger,
) *ReservationService {
	return &ReservationService{
		reservationRepo: reservationRepo,
		ticketTypeRepo:  ticketTypeRepo,
		eventRepo:       eventRepo,
		uow:             uow,
		cfg:             cfg,
		log:             log,
	}
}

func (s *ReservationService) Create(ctx context.Context, userID uuid.UUID, req dto.CreateReservationRequest) (map[string]interface{}, error) {
	eventID, _ := uuid.Parse(req.EventID)
	ticketTypeID, _ := uuid.Parse(req.TicketTypeID)

	event, err := s.eventRepo.FindByID(ctx, eventID)
	if err != nil {
		return nil, err
	}
	if event.Status != entity.EventStatusPublished {
		return nil, apperrors.Wrap(nil, apperrors.ErrBadRequest.StatusCode, "EVENT_NOT_PUBLISHED", "Event is not available for booking")
	}

	ticketType, err := s.ticketTypeRepo.FindByID(ctx, ticketTypeID)
	if err != nil {
		return nil, err
	}

	if ticketType.AvailableQuantity() < req.Quantity {
		return nil, apperrors.ErrInsufficientSeats
	}
	if req.Quantity > ticketType.MaxPerOrder {
		return nil, apperrors.Wrap(nil, apperrors.ErrBadRequest.StatusCode, "MAX_EXCEEDED", "Quantity exceeds max per order")
	}

	var reservation *entity.Reservation

	err = s.uow.WithTransaction(ctx, func(txCtx context.Context) error {
		if existing, _ := s.reservationRepo.FindActiveByUserAndEvent(txCtx, userID, eventID); existing != nil {
			return apperrors.Wrap(nil, apperrors.ErrConflict.StatusCode, "ACTIVE_RESERVATION", "You already have an active reservation")
		}

		if err := s.ticketTypeRepo.ReserveQuantity(txCtx, ticketTypeID, req.Quantity); err != nil {
			return err
		}

		reservation = &entity.Reservation{
			UserID:       userID,
			EventID:      eventID,
			TicketTypeID: ticketTypeID,
			Quantity:     req.Quantity,
			Status:       entity.ReservationStatusPending,
			ExpiresAt:    time.Now().Add(s.cfg.Business.ReservationExpiry),
		}

		return s.reservationRepo.Create(txCtx, reservation)
	})
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"id":             reservation.ID.String(),
		"event_id":       reservation.EventID.String(),
		"ticket_type_id": reservation.TicketTypeID.String(),
		"quantity":       reservation.Quantity,
		"status":         reservation.Status,
		"expires_at":     reservation.ExpiresAt.Format(time.RFC3339),
	}, nil
}

type OrderService struct {
	orderRepo       domain.OrderRepository
	reservationRepo domain.ReservationRepository
	promoRepo       domain.PromoCodeRepository
	ticketRepo      domain.TicketRepository
	paymentRepo     domain.PaymentRepository
	ticketTypeRepo  domain.TicketTypeRepository
	uow             domain.UnitOfWork
	notifSvc        *NotificationService
	log             *zap.Logger
}

func NewOrderService(
	orderRepo domain.OrderRepository,
	reservationRepo domain.ReservationRepository,
	promoRepo domain.PromoCodeRepository,
	ticketRepo domain.TicketRepository,
	paymentRepo domain.PaymentRepository,
	ticketTypeRepo domain.TicketTypeRepository,
	uow domain.UnitOfWork,
	notifSvc *NotificationService,
	log *zap.Logger,
) *OrderService {
	return &OrderService{
		orderRepo:       orderRepo,
		reservationRepo: reservationRepo,
		promoRepo:       promoRepo,
		ticketRepo:      ticketRepo,
		paymentRepo:     paymentRepo,
		ticketTypeRepo:  ticketTypeRepo,
		uow:             uow,
		notifSvc:        notifSvc,
		log:             log,
	}
}

func (s *OrderService) CreateFromReservation(ctx context.Context, userID uuid.UUID, req dto.CreateOrderRequest) (map[string]interface{}, error) {
	reservationID, _ := uuid.Parse(req.ReservationID)

	reservation, err := s.reservationRepo.FindByID(ctx, reservationID)
	if err != nil {
		return nil, err
	}

	if reservation.UserID != userID {
		return nil, apperrors.ErrForbidden
	}
	if reservation.Status != entity.ReservationStatusPending {
		return nil, apperrors.Wrap(nil, apperrors.ErrBadRequest.StatusCode, "INVALID_RESERVATION", "Reservation is not active")
	}
	if time.Now().After(reservation.ExpiresAt) {
		return nil, apperrors.ErrReservationExpired
	}

	ticketType, err := s.ticketTypeRepo.FindByID(ctx, reservation.TicketTypeID)
	if err != nil {
		return nil, err
	}

	subtotal := ticketType.Price * int64(reservation.Quantity)
	discount := int64(0)
	var promoID *uuid.UUID

	if req.PromoCode != "" {
		promo, err := s.promoRepo.FindByCode(ctx, req.PromoCode)
		if err != nil {
			return nil, err
		}
		now := time.Now()
		if now.Before(promo.ValidFrom) || now.After(promo.ValidUntil) {
			return nil, apperrors.ErrPromoCodeInvalid
		}
		if promo.MaxUses != nil && promo.UsedCount >= *promo.MaxUses {
			return nil, apperrors.ErrPromoCodeInvalid
		}
		discount = calculateDiscount(promo, subtotal)
		promoID = &promo.ID
	}

	total := subtotal - discount
	if total < 0 {
		total = 0
	}

	var order *entity.Order

	err = s.uow.WithTransaction(ctx, func(txCtx context.Context) error {
		order = &entity.Order{
			UserID:         userID,
			EventID:        reservation.EventID,
			OrderNumber:    formatOrderNumber(),
			Status:         entity.OrderStatusPending,
			SubtotalAmount: subtotal,
			DiscountAmount: discount,
			TotalAmount:    total,
			Currency:       ticketType.Currency,
			PromoCodeID:    promoID,
		}

		if err := s.orderRepo.Create(txCtx, order); err != nil {
			return err
		}

		item := &entity.OrderItem{
			OrderID:      order.ID,
			TicketTypeID: reservation.TicketTypeID,
			Quantity:     reservation.Quantity,
			UnitPrice:    ticketType.Price,
			TotalPrice:   subtotal,
		}
		if err := s.orderRepo.CreateItem(txCtx, item); err != nil {
			return err
		}
		order.Items = []entity.OrderItem{*item}

		reservation.Status = entity.ReservationStatusConfirmed
		reservation.OrderID = &order.ID
		return s.reservationRepo.Update(txCtx, reservation)
	})
	if err != nil {
		return nil, err
	}

	if promoID != nil {
		_ = s.promoRepo.IncrementUsage(ctx, *promoID)
	}

	return mapper.OrderToResponse(order), nil
}

func calculateDiscount(promo *entity.PromoCode, subtotal int64) int64 {
	if promo.MinOrderAmount != nil && subtotal < *promo.MinOrderAmount {
		return 0
	}
	switch promo.Type {
	case entity.PromoCodePercentage:
		return subtotal * promo.Value / 100
	case entity.PromoCodeFixed:
		if promo.Value > subtotal {
			return subtotal
		}
		return promo.Value
	}
	return 0
}

func (s *OrderService) GetByID(ctx context.Context, userID, orderID uuid.UUID) (map[string]interface{}, error) {
	order, err := s.orderRepo.FindByID(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if order.UserID != userID {
		return nil, apperrors.ErrForbidden
	}
	return mapper.OrderToResponse(order), nil
}

func (s *OrderService) List(ctx context.Context, userID uuid.UUID, params pagination.Params) ([]map[string]interface{}, pagination.Meta, error) {
	orders, total, err := s.orderRepo.ListByUser(ctx, userID, params)
	if err != nil {
		return nil, pagination.Meta{}, err
	}

	result := make([]map[string]interface{}, len(orders))
	for i := range orders {
		result[i] = mapper.OrderToResponse(&orders[i])
	}

	return result, pagination.NewMeta(params, total), nil
}

type PaymentService struct {
	paymentRepo domain.PaymentRepository
	orderRepo   domain.OrderRepository
	ticketRepo  domain.TicketRepository
	uow         domain.UnitOfWork
	notifSvc    *NotificationService
	log         *zap.Logger
}

func NewPaymentService(
	paymentRepo domain.PaymentRepository,
	orderRepo domain.OrderRepository,
	ticketRepo domain.TicketRepository,
	uow domain.UnitOfWork,
	notifSvc *NotificationService,
	log *zap.Logger,
) *PaymentService {
	return &PaymentService{
		paymentRepo: paymentRepo,
		orderRepo:   orderRepo,
		ticketRepo:  ticketRepo,
		uow:         uow,
		notifSvc:    notifSvc,
		log:         log,
	}
}

func (s *PaymentService) CreateIntent(ctx context.Context, userID uuid.UUID, req dto.PaymentIntentRequest) (map[string]interface{}, error) {
	orderID, _ := uuid.Parse(req.OrderID)

	order, err := s.orderRepo.FindByID(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if order.UserID != userID {
		return nil, apperrors.ErrForbidden
	}
	if order.Status != entity.OrderStatusPending {
		return nil, apperrors.Wrap(nil, apperrors.ErrBadRequest.StatusCode, "ORDER_NOT_PENDING", "Order is not pending payment")
	}

	intentID := fmt.Sprintf("pi_%s", uuid.New().String())
	payment := &entity.Payment{
		OrderID:         orderID,
		PaymentIntentID: intentID,
		Status:          entity.PaymentStatusPending,
		Amount:          order.TotalAmount,
		Currency:        order.Currency,
	}
	if req.PaymentMethod != "" {
		payment.PaymentMethod = &req.PaymentMethod
	}

	if err := s.paymentRepo.Create(ctx, payment); err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"payment_intent_id": intentID,
		"amount":            payment.Amount,
		"currency":          payment.Currency,
		"status":            payment.Status,
		"order_id":          orderID.String(),
	}, nil
}

func (s *PaymentService) ConfirmPayment(ctx context.Context, intentID string) (map[string]interface{}, error) {
	payment, err := s.paymentRepo.FindByIntentID(ctx, intentID)
	if err != nil {
		return nil, err
	}

	order, err := s.orderRepo.FindByID(ctx, payment.OrderID)
	if err != nil {
		return nil, err
	}

	err = s.uow.WithTransaction(ctx, func(txCtx context.Context) error {
		payment.Status = entity.PaymentStatusSucceeded
		if err := s.paymentRepo.Update(txCtx, payment); err != nil {
			return err
		}

		order.Status = entity.OrderStatusPaid
		invoiceNum := fmt.Sprintf("INV-%s", order.OrderNumber)
		order.InvoiceNumber = &invoiceNum
		if err := s.orderRepo.Update(txCtx, order); err != nil {
			return err
		}

		return s.generateTickets(txCtx, order)
	})
	if err != nil {
		return nil, err
	}

	_ = s.notifSvc.SendOrderConfirmation(ctx, order.UserID, order.ID.String())

	return map[string]interface{}{
		"payment_intent_id": intentID,
		"status":            entity.PaymentStatusSucceeded,
		"invoice_number":    *order.InvoiceNumber,
	}, nil
}

func (s *PaymentService) generateTickets(ctx context.Context, order *entity.Order) error {
	var tickets []entity.Ticket
	for _, item := range order.Items {
		for i := 0; i < item.Quantity; i++ {
			code := fmt.Sprintf("TKT-%s", uuid.New().String()[:12])
			tickets = append(tickets, entity.Ticket{
				OrderID:      order.ID,
				EventID:      order.EventID,
				TicketTypeID: item.TicketTypeID,
				UserID:       order.UserID,
				TicketCode:   code,
				QRCodeData:   code,
				Status:       entity.TicketStatusValid,
			})
		}
	}
	return s.ticketRepo.CreateBatch(ctx, tickets)
}

func (s *PaymentService) Refund(ctx context.Context, paymentID uuid.UUID, req dto.RefundRequest) (map[string]interface{}, error) {
	payment, err := s.paymentRepo.FindByID(ctx, paymentID)
	if err != nil {
		return nil, err
	}

	refundAmount := payment.Amount - payment.RefundedAmount
	if req.Amount != nil {
		refundAmount = *req.Amount
	}

	if refundAmount <= 0 || refundAmount > payment.Amount-payment.RefundedAmount {
		return nil, apperrors.ErrBadRequest
	}

	payment.RefundedAmount += refundAmount
	if payment.RefundedAmount >= payment.Amount {
		payment.Status = entity.PaymentStatusRefunded
	} else {
		payment.Status = entity.PaymentStatusPartiallyRefunded
	}

	if err := s.paymentRepo.Update(ctx, payment); err != nil {
		return nil, err
	}

	order, _ := s.orderRepo.FindByID(ctx, payment.OrderID)
	if order != nil && payment.Status == entity.PaymentStatusRefunded {
		order.Status = entity.OrderStatusRefunded
		_ = s.orderRepo.Update(ctx, order)
	}

	return map[string]interface{}{
		"payment_id":      payment.ID.String(),
		"refunded_amount": refundAmount,
		"status":          payment.Status,
	}, nil
}

type TicketService struct {
	ticketRepo  domain.TicketRepository
	checkInRepo domain.CheckInRepository
	eventRepo   domain.EventRepository
	log         *zap.Logger
}

func NewTicketService(
	ticketRepo domain.TicketRepository,
	checkInRepo domain.CheckInRepository,
	eventRepo domain.EventRepository,
	log *zap.Logger,
) *TicketService {
	return &TicketService{ticketRepo: ticketRepo, checkInRepo: checkInRepo, eventRepo: eventRepo, log: log}
}

func (s *TicketService) Validate(ctx context.Context, code string) (map[string]interface{}, error) {
	ticket, err := s.ticketRepo.FindByCode(ctx, code)
	if err != nil {
		return nil, err
	}

	valid := ticket.Status == entity.TicketStatusValid
	return map[string]interface{}{
		"valid":       valid,
		"ticket_code": ticket.TicketCode,
		"status":      ticket.Status,
		"event_id":    ticket.EventID.String(),
	}, nil
}

func (s *TicketService) CheckIn(ctx context.Context, scannerID uuid.UUID, req dto.CheckInRequest) (map[string]interface{}, error) {
	ticket, err := s.ticketRepo.FindByCode(ctx, req.TicketCode)
	if err != nil {
		return nil, err
	}

	success := false
	var checkErr error

	if ticket.Status == entity.TicketStatusUsed {
		checkErr = apperrors.ErrDuplicateEntry
	} else if ticket.Status != entity.TicketStatusValid {
		checkErr = apperrors.Wrap(nil, apperrors.ErrBadRequest.StatusCode, "INVALID_TICKET", "Ticket is not valid")
	} else {
		now := time.Now()
		ticket.Status = entity.TicketStatusUsed
		ticket.CheckedInAt = &now
		if err := s.ticketRepo.Update(ctx, ticket); err != nil {
			return nil, err
		}
		success = true
	}

	log := &entity.CheckInLog{
		TicketID:  ticket.ID,
		EventID:   ticket.EventID,
		ScannedBy: scannerID,
		ScannedAt: time.Now(),
		Success:   success,
	}
	if req.DeviceInfo != "" {
		log.DeviceInfo = &req.DeviceInfo
	}
	if req.Location != "" {
		log.Location = &req.Location
	}
	_ = s.checkInRepo.Create(ctx, log)

	if checkErr != nil {
		return nil, checkErr
	}

	return map[string]interface{}{
		"success":     true,
		"ticket_code": ticket.TicketCode,
		"checked_in_at": ticket.CheckedInAt.Format(time.RFC3339),
	}, nil
}

func (s *TicketService) GetQRCode(ctx context.Context, userID, ticketID uuid.UUID) (map[string]interface{}, error) {
	ticket, err := s.ticketRepo.FindByID(ctx, ticketID)
	if err != nil {
		return nil, err
	}
	if ticket.UserID != userID {
		return nil, apperrors.ErrForbidden
	}

	png, err := qrcode.Encode(ticket.QRCodeData, qrcode.Medium, 256)
	if err != nil {
		return nil, err
	}

	return mapper.TicketToResponse(ticket, base64.StdEncoding.EncodeToString(png)), nil
}

func (s *TicketService) ListByUser(ctx context.Context, userID uuid.UUID, params pagination.Params) ([]map[string]interface{}, pagination.Meta, error) {
	tickets, total, err := s.ticketRepo.ListByUser(ctx, userID, params)
	if err != nil {
		return nil, pagination.Meta{}, err
	}

	result := make([]map[string]interface{}, len(tickets))
	for i := range tickets {
		result[i] = mapper.TicketToResponse(&tickets[i], "")
	}

	return result, pagination.NewMeta(params, total), nil
}

type AdminService struct {
	adminRepo domain.AdminRepository
	log       *zap.Logger
}

func NewAdminService(adminRepo domain.AdminRepository, log *zap.Logger) *AdminService {
	return &AdminService{adminRepo: adminRepo, log: log}
}

func (s *AdminService) Dashboard(ctx context.Context) (*domain.DashboardStats, error) {
	return s.adminRepo.GetDashboardStats(ctx)
}

func (s *AdminService) Revenue(ctx context.Context, period string) ([]domain.RevenueStat, error) {
	return s.adminRepo.GetRevenueStats(ctx, period)
}

func (s *AdminService) TopEvents(ctx context.Context, limit int) ([]domain.TopEvent, error) {
	if limit <= 0 {
		limit = 10
	}
	return s.adminRepo.GetTopEvents(ctx, limit)
}

func (s *AdminService) UserAnalytics(ctx context.Context) (*domain.UserAnalytics, error) {
	return s.adminRepo.GetUserAnalytics(ctx)
}

type PromoCodeService struct {
	promoRepo domain.PromoCodeRepository
	log       *zap.Logger
}

func NewPromoCodeService(promoRepo domain.PromoCodeRepository, log *zap.Logger) *PromoCodeService {
	return &PromoCodeService{promoRepo: promoRepo, log: log}
}

func (s *PromoCodeService) Create(ctx context.Context, req dto.CreatePromoCodeRequest) (map[string]interface{}, error) {
	validFrom, err := time.Parse(time.RFC3339, req.ValidFrom)
	if err != nil {
		return nil, apperrors.ErrBadRequest
	}
	validUntil, err := time.Parse(time.RFC3339, req.ValidUntil)
	if err != nil {
		return nil, apperrors.ErrBadRequest
	}

	promo := &entity.PromoCode{
		Code:           req.Code,
		Type:           entity.PromoCodeType(req.Type),
		Value:          req.Value,
		MaxUses:        req.MaxUses,
		MinOrderAmount: req.MinOrderAmount,
		ValidFrom:      validFrom,
		ValidUntil:     validUntil,
		IsActive:       true,
	}
	if req.Description != "" {
		promo.Description = &req.Description
	}
	if req.EventID != "" {
		id, _ := uuid.Parse(req.EventID)
		promo.EventID = &id
	}

	if err := s.promoRepo.Create(ctx, promo); err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"id":   promo.ID.String(),
		"code": promo.Code,
		"type": promo.Type,
	}, nil
}
