package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/berkayvuranok/ticketforge/internal/domain"
	"github.com/berkayvuranok/ticketforge/internal/entity"
	"github.com/berkayvuranok/ticketforge/pkg/apperrors"
	"github.com/berkayvuranok/ticketforge/pkg/pagination"
	"gorm.io/gorm"
)

type orderRepository struct {
	baseRepository
}

func NewOrderRepository(db *gorm.DB) domain.OrderRepository {
	return &orderRepository{baseRepository: baseRepository{db: db}}
}

func (r *orderRepository) Create(ctx context.Context, order *entity.Order) error {
	return getDB(ctx, r.db).Create(order).Error
}

func (r *orderRepository) CreateItem(ctx context.Context, item *entity.OrderItem) error {
	return getDB(ctx, r.db).Create(item).Error
}

func (r *orderRepository) FindByID(ctx context.Context, id uuid.UUID) (*entity.Order, error) {
	var order entity.Order
	err := getDB(ctx, r.db).
		Preload("Items.TicketType").
		Preload("Payment").
		Preload("Tickets").
		Preload("Event").
		First(&order, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.ErrNotFound
		}
		return nil, err
	}
	return &order, nil
}

func (r *orderRepository) FindByOrderNumber(ctx context.Context, orderNumber string) (*entity.Order, error) {
	var order entity.Order
	err := getDB(ctx, r.db).
		Preload("Items.TicketType").
		Preload("Payment").
		Preload("Tickets").
		First(&order, "order_number = ?", orderNumber).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.ErrNotFound
		}
		return nil, err
	}
	return &order, nil
}

func (r *orderRepository) Update(ctx context.Context, order *entity.Order) error {
	return getDB(ctx, r.db).Save(order).Error
}

func (r *orderRepository) ListByUser(ctx context.Context, userID uuid.UUID, params pagination.Params) ([]entity.Order, int64, error) {
	var orders []entity.Order
	var total int64

	db := getDB(ctx, r.db).Model(&entity.Order{}).Where("user_id = ?", userID)
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := params.Apply(db).Preload("Event").Preload("Items").Find(&orders).Error
	return orders, total, err
}

type paymentRepository struct {
	baseRepository
}

func NewPaymentRepository(db *gorm.DB) domain.PaymentRepository {
	return &paymentRepository{baseRepository: baseRepository{db: db}}
}

func (r *paymentRepository) Create(ctx context.Context, payment *entity.Payment) error {
	return getDB(ctx, r.db).Create(payment).Error
}

func (r *paymentRepository) FindByID(ctx context.Context, id uuid.UUID) (*entity.Payment, error) {
	var payment entity.Payment
	err := getDB(ctx, r.db).First(&payment, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.ErrNotFound
		}
		return nil, err
	}
	return &payment, nil
}

func (r *paymentRepository) FindByOrderID(ctx context.Context, orderID uuid.UUID) (*entity.Payment, error) {
	var payment entity.Payment
	err := getDB(ctx, r.db).First(&payment, "order_id = ?", orderID).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.ErrNotFound
		}
		return nil, err
	}
	return &payment, nil
}

func (r *paymentRepository) FindByIntentID(ctx context.Context, intentID string) (*entity.Payment, error) {
	var payment entity.Payment
	err := getDB(ctx, r.db).First(&payment, "payment_intent_id = ?", intentID).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.ErrNotFound
		}
		return nil, err
	}
	return &payment, nil
}

func (r *paymentRepository) Update(ctx context.Context, payment *entity.Payment) error {
	return getDB(ctx, r.db).Save(payment).Error
}

type promoCodeRepository struct {
	baseRepository
}

func NewPromoCodeRepository(db *gorm.DB) domain.PromoCodeRepository {
	return &promoCodeRepository{baseRepository: baseRepository{db: db}}
}

func (r *promoCodeRepository) Create(ctx context.Context, promo *entity.PromoCode) error {
	return getDB(ctx, r.db).Create(promo).Error
}

func (r *promoCodeRepository) FindByCode(ctx context.Context, code string) (*entity.PromoCode, error) {
	var promo entity.PromoCode
	err := getDB(ctx, r.db).First(&promo, "code = ? AND is_active = true", code).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.ErrPromoCodeInvalid
		}
		return nil, err
	}
	return &promo, nil
}

func (r *promoCodeRepository) FindByID(ctx context.Context, id uuid.UUID) (*entity.PromoCode, error) {
	var promo entity.PromoCode
	err := getDB(ctx, r.db).First(&promo, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.ErrNotFound
		}
		return nil, err
	}
	return &promo, nil
}

func (r *promoCodeRepository) IncrementUsage(ctx context.Context, id uuid.UUID) error {
	return getDB(ctx, r.db).Model(&entity.PromoCode{}).
		Where("id = ?", id).
		Update("used_count", gorm.Expr("used_count + 1")).Error
}

func (r *promoCodeRepository) List(ctx context.Context, params pagination.Params) ([]entity.PromoCode, int64, error) {
	var promos []entity.PromoCode
	var total int64

	db := getDB(ctx, r.db).Model(&entity.PromoCode{})
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := params.Apply(db).Find(&promos).Error
	return promos, total, err
}

type ticketRepository struct {
	baseRepository
}

func NewTicketRepository(db *gorm.DB) domain.TicketRepository {
	return &ticketRepository{baseRepository: baseRepository{db: db}}
}

func (r *ticketRepository) CreateBatch(ctx context.Context, tickets []entity.Ticket) error {
	return getDB(ctx, r.db).Create(&tickets).Error
}

func (r *ticketRepository) FindByID(ctx context.Context, id uuid.UUID) (*entity.Ticket, error) {
	var ticket entity.Ticket
	err := getDB(ctx, r.db).Preload("TicketType").Preload("Event").First(&ticket, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.ErrNotFound
		}
		return nil, err
	}
	return &ticket, nil
}

func (r *ticketRepository) FindByCode(ctx context.Context, code string) (*entity.Ticket, error) {
	var ticket entity.Ticket
	err := getDB(ctx, r.db).
		Preload("TicketType").
		Preload("Event").
		Preload("User").
		First(&ticket, "ticket_code = ?", code).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.ErrNotFound
		}
		return nil, err
	}
	return &ticket, nil
}

func (r *ticketRepository) Update(ctx context.Context, ticket *entity.Ticket) error {
	return getDB(ctx, r.db).Save(ticket).Error
}

func (r *ticketRepository) ListByOrder(ctx context.Context, orderID uuid.UUID) ([]entity.Ticket, error) {
	var tickets []entity.Ticket
	err := getDB(ctx, r.db).Where("order_id = ?", orderID).Find(&tickets).Error
	return tickets, err
}

func (r *ticketRepository) ListByUser(ctx context.Context, userID uuid.UUID, params pagination.Params) ([]entity.Ticket, int64, error) {
	var tickets []entity.Ticket
	var total int64

	db := getDB(ctx, r.db).Model(&entity.Ticket{}).Where("user_id = ?", userID)
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := params.Apply(db).Preload("Event").Preload("TicketType").Find(&tickets).Error
	return tickets, total, err
}

type checkInRepository struct {
	baseRepository
}

func NewCheckInRepository(db *gorm.DB) domain.CheckInRepository {
	return &checkInRepository{baseRepository: baseRepository{db: db}}
}

func (r *checkInRepository) Create(ctx context.Context, log *entity.CheckInLog) error {
	return getDB(ctx, r.db).Create(log).Error
}

func (r *checkInRepository) ListByEvent(ctx context.Context, eventID uuid.UUID, params pagination.Params) ([]entity.CheckInLog, int64, error) {
	var logs []entity.CheckInLog
	var total int64

	db := getDB(ctx, r.db).Model(&entity.CheckInLog{}).Where("event_id = ?", eventID)
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := params.Apply(db).Preload("Ticket").Find(&logs).Error
	return logs, total, err
}

type notificationRepository struct {
	baseRepository
}

func NewNotificationRepository(db *gorm.DB) domain.NotificationRepository {
	return &notificationRepository{baseRepository: baseRepository{db: db}}
}

func (r *notificationRepository) Create(ctx context.Context, n *entity.Notification) error {
	return getDB(ctx, r.db).Create(n).Error
}

func (r *notificationRepository) FindByID(ctx context.Context, id uuid.UUID) (*entity.Notification, error) {
	var n entity.Notification
	err := getDB(ctx, r.db).First(&n, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.ErrNotFound
		}
		return nil, err
	}
	return &n, nil
}

func (r *notificationRepository) ListByUser(ctx context.Context, userID uuid.UUID, params pagination.Params) ([]entity.Notification, int64, error) {
	var notifications []entity.Notification
	var total int64

	db := getDB(ctx, r.db).Model(&entity.Notification{}).Where("user_id = ?", userID)
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := params.Apply(db).Find(&notifications).Error
	return notifications, total, err
}

func (r *notificationRepository) MarkAsRead(ctx context.Context, id uuid.UUID) error {
	return getDB(ctx, r.db).Model(&entity.Notification{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{"status": entity.NotificationStatusRead, "read_at": gorm.Expr("NOW()")}).Error
}

func (r *notificationRepository) MarkAllAsRead(ctx context.Context, userID uuid.UUID) error {
	return getDB(ctx, r.db).Model(&entity.Notification{}).
		Where("user_id = ? AND status != ?", userID, entity.NotificationStatusRead).
		Updates(map[string]interface{}{"status": entity.NotificationStatusRead, "read_at": gorm.Expr("NOW()")}).Error
}

type activityLogRepository struct {
	baseRepository
}

func NewActivityLogRepository(db *gorm.DB) domain.ActivityLogRepository {
	return &activityLogRepository{baseRepository: baseRepository{db: db}}
}

func (r *activityLogRepository) Create(ctx context.Context, log *entity.ActivityLog) error {
	return getDB(ctx, r.db).Create(log).Error
}

func (r *activityLogRepository) List(ctx context.Context, params pagination.Params) ([]entity.ActivityLog, int64, error) {
	var logs []entity.ActivityLog
	var total int64

	db := getDB(ctx, r.db).Model(&entity.ActivityLog{})
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := params.Apply(db).Find(&logs).Error
	return logs, total, err
}

type auditLogRepository struct {
	baseRepository
}

func NewAuditLogRepository(db *gorm.DB) domain.AuditLogRepository {
	return &auditLogRepository{baseRepository: baseRepository{db: db}}
}

func (r *auditLogRepository) Create(ctx context.Context, log *entity.AuditLog) error {
	return getDB(ctx, r.db).Create(log).Error
}

func (r *auditLogRepository) List(ctx context.Context, params pagination.Params) ([]entity.AuditLog, int64, error) {
	var logs []entity.AuditLog
	var total int64

	db := getDB(ctx, r.db).Model(&entity.AuditLog{})
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := params.Apply(db).Find(&logs).Error
	return logs, total, err
}

type adminRepository struct {
	baseRepository
}

func NewAdminRepository(db *gorm.DB) domain.AdminRepository {
	return &adminRepository{baseRepository: baseRepository{db: db}}
}

func (r *adminRepository) GetDashboardStats(ctx context.Context) (*domain.DashboardStats, error) {
	var stats domain.DashboardStats
	db := getDB(ctx, r.db)

	if err := db.Model(&entity.User{}).Count(&stats.TotalUsers).Error; err != nil {
		return nil, err
	}
	if err := db.Model(&entity.Event{}).Count(&stats.TotalEvents).Error; err != nil {
		return nil, err
	}
	if err := db.Model(&entity.Order{}).Where("status = ?", entity.OrderStatusPaid).Count(&stats.TotalOrders).Error; err != nil {
		return nil, err
	}
	if err := db.Model(&entity.Payment{}).Where("status = ?", entity.PaymentStatusSucceeded).
		Select("COALESCE(SUM(amount - refunded_amount), 0)").Scan(&stats.TotalRevenue).Error; err != nil {
		return nil, err
	}
	if err := db.Model(&entity.Reservation{}).Where("status = ?", entity.ReservationStatusPending).Count(&stats.ActiveReservations).Error; err != nil {
		return nil, err
	}
	if err := db.Model(&entity.Ticket{}).Where("status != ?", entity.TicketStatusCancelled).Count(&stats.TicketsSold).Error; err != nil {
		return nil, err
	}

	return &stats, nil
}

func (r *adminRepository) GetRevenueStats(ctx context.Context, period string) ([]domain.RevenueStat, error) {
	var stats []domain.RevenueStat
	trunc := "month"
	if period == "daily" {
		trunc = "day"
	} else if period == "weekly" {
		trunc = "week"
	}

	query := fmt.Sprintf(`
		SELECT date_trunc('%s', created_at) AS period,
		       COALESCE(SUM(amount - refunded_amount), 0) AS revenue,
		       COUNT(*) AS orders
		FROM payments
		WHERE status = 'succeeded'
		GROUP BY 1
		ORDER BY 1 DESC
		LIMIT 12
	`, trunc)

	err := getDB(ctx, r.db).Raw(query).Scan(&stats).Error
	return stats, err
}

func (r *adminRepository) GetTopEvents(ctx context.Context, limit int) ([]domain.TopEvent, error) {
	var events []domain.TopEvent
	err := getDB(ctx, r.db).Raw(`
		SELECT e.id AS event_id, e.title,
		       COUNT(t.id) AS tickets_sold,
		       COALESCE(SUM(oi.total_price), 0) AS revenue
		FROM events e
		LEFT JOIN tickets t ON t.event_id = e.id AND t.status != 'cancelled'
		LEFT JOIN order_items oi ON oi.ticket_type_id IN (
			SELECT id FROM ticket_types WHERE event_id = e.id
		)
		GROUP BY e.id, e.title
		ORDER BY tickets_sold DESC
		LIMIT ?
	`, limit).Scan(&events).Error
	return events, err
}

func (r *adminRepository) GetUserAnalytics(ctx context.Context) (*domain.UserAnalytics, error) {
	var analytics domain.UserAnalytics
	db := getDB(ctx, r.db)

	db.Model(&entity.User{}).Where("created_at >= CURRENT_DATE").Count(&analytics.NewUsersToday)
	db.Model(&entity.User{}).Where("created_at >= date_trunc('week', CURRENT_DATE)").Count(&analytics.NewUsersThisWeek)
	db.Model(&entity.User{}).Where("created_at >= date_trunc('month', CURRENT_DATE)").Count(&analytics.NewUsersThisMonth)
	db.Model(&entity.User{}).Where("last_login_at >= NOW() - INTERVAL '30 days'").Count(&analytics.ActiveUsers)

	return &analytics, nil
}
