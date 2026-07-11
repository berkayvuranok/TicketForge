package domain

import (
	"context"

	"github.com/google/uuid"
	"github.com/berkayvuranok/ticketforge/internal/entity"
	"github.com/berkayvuranok/ticketforge/pkg/pagination"
)

type UserRepository interface {
	Create(ctx context.Context, user *entity.User) error
	FindByID(ctx context.Context, id uuid.UUID) (*entity.User, error)
	FindByEmail(ctx context.Context, email string) (*entity.User, error)
	Update(ctx context.Context, user *entity.User) error
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, params pagination.Params) ([]entity.User, int64, error)
}

type RefreshTokenRepository interface {
	Create(ctx context.Context, token *entity.RefreshToken) error
	FindByHash(ctx context.Context, hash string) (*entity.RefreshToken, error)
	Revoke(ctx context.Context, id uuid.UUID) error
	RevokeAllForUser(ctx context.Context, userID uuid.UUID) error
}

type EmailVerificationRepository interface {
	Create(ctx context.Context, token *entity.EmailVerificationToken) error
	FindByToken(ctx context.Context, token string) (*entity.EmailVerificationToken, error)
	MarkUsed(ctx context.Context, id uuid.UUID) error
}

type PasswordResetRepository interface {
	Create(ctx context.Context, token *entity.PasswordResetToken) error
	FindByToken(ctx context.Context, token string) (*entity.PasswordResetToken, error)
	MarkUsed(ctx context.Context, id uuid.UUID) error
}

type OrganizationRepository interface {
	Create(ctx context.Context, org *entity.Organization) error
	FindByID(ctx context.Context, id uuid.UUID) (*entity.Organization, error)
	FindBySlug(ctx context.Context, slug string) (*entity.Organization, error)
	Update(ctx context.Context, org *entity.Organization) error
	ListByUser(ctx context.Context, userID uuid.UUID, params pagination.Params) ([]entity.Organization, int64, error)
	AddMember(ctx context.Context, member *entity.OrganizationMember) error
	FindMember(ctx context.Context, orgID, userID uuid.UUID) (*entity.OrganizationMember, error)
	CreateInvite(ctx context.Context, invite *entity.OrganizationInvite) error
	FindInviteByToken(ctx context.Context, token string) (*entity.OrganizationInvite, error)
}

type VenueRepository interface {
	Create(ctx context.Context, venue *entity.Venue) error
	FindByID(ctx context.Context, id uuid.UUID) (*entity.Venue, error)
	Update(ctx context.Context, venue *entity.Venue) error
	Delete(ctx context.Context, id uuid.UUID) error
	ListByOrganization(ctx context.Context, orgID uuid.UUID, params pagination.Params) ([]entity.Venue, int64, error)
	AddImage(ctx context.Context, image *entity.VenueImage) error
}

type EventRepository interface {
	Create(ctx context.Context, event *entity.Event) error
	FindByID(ctx context.Context, id uuid.UUID) (*entity.Event, error)
	FindBySlug(ctx context.Context, slug string) (*entity.Event, error)
	Update(ctx context.Context, event *entity.Event) error
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, filters EventFilters, params pagination.Params) ([]entity.Event, int64, error)
	Search(ctx context.Context, query string, params pagination.Params) ([]entity.Event, int64, error)
}

type EventFilters struct {
	OrganizationID *uuid.UUID
	CategoryID     *uuid.UUID
	Status         *entity.EventStatus
	City           *string
	StartDateFrom  *string
	StartDateTo    *string
}

type TicketTypeRepository interface {
	Create(ctx context.Context, ticketType *entity.TicketType) error
	FindByID(ctx context.Context, id uuid.UUID) (*entity.TicketType, error)
	Update(ctx context.Context, ticketType *entity.TicketType) error
	ListByEvent(ctx context.Context, eventID uuid.UUID) ([]entity.TicketType, error)
	ReserveQuantity(ctx context.Context, id uuid.UUID, quantity int) error
	ReleaseQuantity(ctx context.Context, id uuid.UUID, quantity int) error
}

type PromoCodeRepository interface {
	Create(ctx context.Context, promo *entity.PromoCode) error
	FindByCode(ctx context.Context, code string) (*entity.PromoCode, error)
	FindByID(ctx context.Context, id uuid.UUID) (*entity.PromoCode, error)
	IncrementUsage(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, params pagination.Params) ([]entity.PromoCode, int64, error)
}

type ReservationRepository interface {
	Create(ctx context.Context, reservation *entity.Reservation) error
	FindByID(ctx context.Context, id uuid.UUID) (*entity.Reservation, error)
	Update(ctx context.Context, reservation *entity.Reservation) error
	FindActiveByUserAndEvent(ctx context.Context, userID, eventID uuid.UUID) (*entity.Reservation, error)
	ExpirePending(ctx context.Context) (int64, error)
}

type OrderRepository interface {
	Create(ctx context.Context, order *entity.Order) error
	CreateItem(ctx context.Context, item *entity.OrderItem) error
	FindByID(ctx context.Context, id uuid.UUID) (*entity.Order, error)
	FindByOrderNumber(ctx context.Context, orderNumber string) (*entity.Order, error)
	Update(ctx context.Context, order *entity.Order) error
	ListByUser(ctx context.Context, userID uuid.UUID, params pagination.Params) ([]entity.Order, int64, error)
}

type PaymentRepository interface {
	Create(ctx context.Context, payment *entity.Payment) error
	FindByID(ctx context.Context, id uuid.UUID) (*entity.Payment, error)
	FindByOrderID(ctx context.Context, orderID uuid.UUID) (*entity.Payment, error)
	FindByIntentID(ctx context.Context, intentID string) (*entity.Payment, error)
	Update(ctx context.Context, payment *entity.Payment) error
}

type TicketRepository interface {
	CreateBatch(ctx context.Context, tickets []entity.Ticket) error
	FindByID(ctx context.Context, id uuid.UUID) (*entity.Ticket, error)
	FindByCode(ctx context.Context, code string) (*entity.Ticket, error)
	Update(ctx context.Context, ticket *entity.Ticket) error
	ListByOrder(ctx context.Context, orderID uuid.UUID) ([]entity.Ticket, error)
	ListByUser(ctx context.Context, userID uuid.UUID, params pagination.Params) ([]entity.Ticket, int64, error)
}

type CheckInRepository interface {
	Create(ctx context.Context, log *entity.CheckInLog) error
	ListByEvent(ctx context.Context, eventID uuid.UUID, params pagination.Params) ([]entity.CheckInLog, int64, error)
}

type NotificationRepository interface {
	Create(ctx context.Context, notification *entity.Notification) error
	FindByID(ctx context.Context, id uuid.UUID) (*entity.Notification, error)
	ListByUser(ctx context.Context, userID uuid.UUID, params pagination.Params) ([]entity.Notification, int64, error)
	MarkAsRead(ctx context.Context, id uuid.UUID) error
	MarkAllAsRead(ctx context.Context, userID uuid.UUID) error
}

type ActivityLogRepository interface {
	Create(ctx context.Context, log *entity.ActivityLog) error
	List(ctx context.Context, params pagination.Params) ([]entity.ActivityLog, int64, error)
}

type AuditLogRepository interface {
	Create(ctx context.Context, log *entity.AuditLog) error
	List(ctx context.Context, params pagination.Params) ([]entity.AuditLog, int64, error)
}

type CategoryRepository interface {
	List(ctx context.Context) ([]entity.Category, error)
	FindByID(ctx context.Context, id uuid.UUID) (*entity.Category, error)
}

type AdminRepository interface {
	GetDashboardStats(ctx context.Context) (*DashboardStats, error)
	GetRevenueStats(ctx context.Context, period string) ([]RevenueStat, error)
	GetTopEvents(ctx context.Context, limit int) ([]TopEvent, error)
	GetUserAnalytics(ctx context.Context) (*UserAnalytics, error)
}

type DashboardStats struct {
	TotalUsers         int64   `json:"total_users"`
	TotalEvents        int64   `json:"total_events"`
	TotalOrders        int64   `json:"total_orders"`
	TotalRevenue       int64   `json:"total_revenue"`
	ActiveReservations int64   `json:"active_reservations"`
	TicketsSold        int64   `json:"tickets_sold"`
	ConversionRate     float64 `json:"conversion_rate"`
}

type RevenueStat struct {
	Period  string `json:"period"`
	Revenue int64  `json:"revenue"`
	Orders  int64  `json:"orders"`
}

type TopEvent struct {
	EventID    uuid.UUID `json:"event_id"`
	Title      string    `json:"title"`
	TicketsSold int64    `json:"tickets_sold"`
	Revenue    int64     `json:"revenue"`
}

type UserAnalytics struct {
	NewUsersToday     int64 `json:"new_users_today"`
	NewUsersThisWeek  int64 `json:"new_users_this_week"`
	NewUsersThisMonth int64 `json:"new_users_this_month"`
	ActiveUsers       int64 `json:"active_users"`
}

type UnitOfWork interface {
	WithTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}
