package entity

import "time"

type ReservationStatus string

const (
	ReservationStatusPending   ReservationStatus = "pending"
	ReservationStatusConfirmed ReservationStatus = "confirmed"
	ReservationStatusExpired   ReservationStatus = "expired"
	ReservationStatusCancelled ReservationStatus = "cancelled"
)

type Reservation struct {
	Base
	UserID       UUID              `gorm:"type:uuid;not null;index" json:"user_id"`
	EventID      UUID              `gorm:"type:uuid;not null;index" json:"event_id"`
	TicketTypeID UUID              `gorm:"type:uuid;not null;index" json:"ticket_type_id"`
	Quantity     int               `gorm:"not null" json:"quantity"`
	Status       ReservationStatus `gorm:"size:20;not null;default:'pending';index" json:"status"`
	ExpiresAt    time.Time         `gorm:"not null;index" json:"expires_at"`
	OrderID      *UUID             `gorm:"type:uuid;index" json:"order_id,omitempty"`

	User       User       `gorm:"foreignKey:UserID" json:"-"`
	Event      Event      `gorm:"foreignKey:EventID" json:"-"`
	TicketType TicketType `gorm:"foreignKey:TicketTypeID" json:"-"`
}

func (Reservation) TableName() string { return "reservations" }

type OrderStatus string

const (
	OrderStatusPending   OrderStatus = "pending"
	OrderStatusPaid      OrderStatus = "paid"
	OrderStatusCancelled OrderStatus = "cancelled"
	OrderStatusRefunded  OrderStatus = "refunded"
)

type Order struct {
	Base
	UserID         UUID        `gorm:"type:uuid;not null;index" json:"user_id"`
	EventID        UUID        `gorm:"type:uuid;not null;index" json:"event_id"`
	OrderNumber    string      `gorm:"size:50;not null;uniqueIndex" json:"order_number"`
	Status         OrderStatus `gorm:"size:20;not null;default:'pending';index" json:"status"`
	SubtotalAmount int64       `gorm:"not null" json:"subtotal_amount"`
	DiscountAmount int64       `gorm:"not null;default:0" json:"discount_amount"`
	TotalAmount    int64       `gorm:"not null" json:"total_amount"`
	Currency       string      `gorm:"size:3;not null;default:'USD'" json:"currency"`
	PromoCodeID    *UUID       `gorm:"type:uuid" json:"promo_code_id,omitempty"`
	InvoiceNumber  *string     `gorm:"size:50;uniqueIndex" json:"invoice_number,omitempty"`

	User      User        `gorm:"foreignKey:UserID" json:"-"`
	Event     Event       `gorm:"foreignKey:EventID" json:"-"`
	Items     []OrderItem `gorm:"foreignKey:OrderID" json:"items,omitempty"`
	Payment   *Payment    `gorm:"foreignKey:OrderID" json:"payment,omitempty"`
	Tickets   []Ticket    `gorm:"foreignKey:OrderID" json:"tickets,omitempty"`
	PromoCode *PromoCode  `gorm:"foreignKey:PromoCodeID" json:"-"`
}

func (Order) TableName() string { return "orders" }

type OrderItem struct {
	Base
	OrderID      UUID  `gorm:"type:uuid;not null;index" json:"order_id"`
	TicketTypeID UUID  `gorm:"type:uuid;not null" json:"ticket_type_id"`
	Quantity     int   `gorm:"not null" json:"quantity"`
	UnitPrice    int64 `gorm:"not null" json:"unit_price"`
	TotalPrice   int64 `gorm:"not null" json:"total_price"`

	Order      Order      `gorm:"foreignKey:OrderID" json:"-"`
	TicketType TicketType `gorm:"foreignKey:TicketTypeID" json:"-"`
}

func (OrderItem) TableName() string { return "order_items" }

type PaymentStatus string

const (
	PaymentStatusPending           PaymentStatus = "pending"
	PaymentStatusProcessing        PaymentStatus = "processing"
	PaymentStatusSucceeded         PaymentStatus = "succeeded"
	PaymentStatusFailed            PaymentStatus = "failed"
	PaymentStatusRefunded          PaymentStatus = "refunded"
	PaymentStatusPartiallyRefunded PaymentStatus = "partially_refunded"
)

type Payment struct {
	Base
	OrderID           UUID          `gorm:"type:uuid;not null;uniqueIndex" json:"order_id"`
	PaymentIntentID   string        `gorm:"size:255;not null;uniqueIndex" json:"payment_intent_id"`
	Status            PaymentStatus `gorm:"size:30;not null;default:'pending';index" json:"status"`
	Amount            int64         `gorm:"not null" json:"amount"`
	Currency          string        `gorm:"size:3;not null;default:'USD'" json:"currency"`
	RefundedAmount    int64         `gorm:"default:0" json:"refunded_amount"`
	PaymentMethod     *string       `gorm:"size:50" json:"payment_method,omitempty"`
	ProviderReference *string       `gorm:"size:255" json:"provider_reference,omitempty"`

	Order Order `gorm:"foreignKey:OrderID" json:"-"`
}

func (Payment) TableName() string { return "payments" }

type TicketStatus string

const (
	TicketStatusValid    TicketStatus = "valid"
	TicketStatusUsed     TicketStatus = "used"
	TicketStatusExpired  TicketStatus = "expired"
	TicketStatusCancelled TicketStatus = "cancelled"
)

type Ticket struct {
	Base
	OrderID      UUID         `gorm:"type:uuid;not null;index" json:"order_id"`
	EventID      UUID         `gorm:"type:uuid;not null;index" json:"event_id"`
	TicketTypeID UUID         `gorm:"type:uuid;not null" json:"ticket_type_id"`
	UserID       UUID         `gorm:"type:uuid;not null;index" json:"user_id"`
	TicketCode   string       `gorm:"size:100;not null;uniqueIndex" json:"ticket_code"`
	QRCodeData   string       `gorm:"type:text;not null" json:"-"`
	Status       TicketStatus `gorm:"size:20;not null;default:'valid';index" json:"status"`
	CheckedInAt  *time.Time   `json:"checked_in_at,omitempty"`

	Order      Order      `gorm:"foreignKey:OrderID" json:"-"`
	Event      Event      `gorm:"foreignKey:EventID" json:"-"`
	TicketType TicketType `gorm:"foreignKey:TicketTypeID" json:"-"`
	User       User       `gorm:"foreignKey:UserID" json:"-"`
}

func (Ticket) TableName() string { return "tickets" }

type CheckInLog struct {
	Base
	TicketID   UUID      `gorm:"type:uuid;not null;index" json:"ticket_id"`
	EventID    UUID      `gorm:"type:uuid;not null;index" json:"event_id"`
	ScannedBy  UUID      `gorm:"type:uuid;not null" json:"scanned_by"`
	ScannedAt  time.Time `gorm:"not null;index" json:"scanned_at"`
	DeviceInfo *string   `gorm:"size:255" json:"device_info,omitempty"`
	Location   *string   `gorm:"size:255" json:"location,omitempty"`
	Success    bool      `gorm:"not null" json:"success"`
	Notes      *string   `gorm:"size:500" json:"notes,omitempty"`

	Ticket  Ticket `gorm:"foreignKey:TicketID" json:"-"`
	Event   Event  `gorm:"foreignKey:EventID" json:"-"`
	Scanner User   `gorm:"foreignKey:ScannedBy" json:"-"`
}

func (CheckInLog) TableName() string { return "check_in_logs" }
