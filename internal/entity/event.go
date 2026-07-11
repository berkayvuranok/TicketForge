package entity

import "time"

type EventStatus string

const (
	EventStatusDraft     EventStatus = "draft"
	EventStatusPublished EventStatus = "published"
	EventStatusCancelled EventStatus = "cancelled"
	EventStatusCompleted EventStatus = "completed"
)

type Event struct {
	Base
	OrganizationID UUID        `gorm:"type:uuid;not null;index" json:"organization_id"`
	VenueID        UUID        `gorm:"type:uuid;not null;index" json:"venue_id"`
	CategoryID     *UUID       `gorm:"type:uuid;index" json:"category_id,omitempty"`
	OrganizerID    UUID        `gorm:"type:uuid;not null;index" json:"organizer_id"`
	Title          string      `gorm:"size:255;not null" json:"title"`
	Slug           string      `gorm:"size:255;not null;uniqueIndex" json:"slug"`
	Description    string      `gorm:"type:text;not null" json:"description"`
	BannerURL      *string     `gorm:"size:500" json:"banner_url,omitempty"`
	Capacity       int         `gorm:"not null;default:0" json:"capacity"`
	StartDate      time.Time   `gorm:"not null;index" json:"start_date"`
	EndDate        time.Time   `gorm:"not null;index" json:"end_date"`
	Status         EventStatus `gorm:"size:20;not null;default:'draft';index" json:"status"`
	PublishedAt    *time.Time  `json:"published_at,omitempty"`
	CancelledAt    *time.Time  `json:"cancelled_at,omitempty"`
	SearchVector   string      `gorm:"type:tsvector;-" json:"-"`

	Organization Organization `gorm:"foreignKey:OrganizationID" json:"-"`
	Venue        Venue        `gorm:"foreignKey:VenueID" json:"-"`
	Category     *Category    `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
	Organizer    User         `gorm:"foreignKey:OrganizerID" json:"-"`
	TicketTypes  []TicketType `gorm:"foreignKey:EventID" json:"ticket_types,omitempty"`
}

func (Event) TableName() string { return "events" }

type Category struct {
	Base
	Name        string  `gorm:"size:100;not null;uniqueIndex" json:"name"`
	Slug        string  `gorm:"size:100;not null;uniqueIndex" json:"slug"`
	Description *string `gorm:"type:text" json:"description,omitempty"`
	Icon        *string `gorm:"size:100" json:"icon,omitempty"`

	Events []Event `gorm:"foreignKey:CategoryID" json:"-"`
}

func (Category) TableName() string { return "categories" }

type TicketTypeKind string

const (
	TicketTypeVIP       TicketTypeKind = "vip"
	TicketTypeStandard  TicketTypeKind = "standard"
	TicketTypeStudent   TicketTypeKind = "student"
	TicketTypeEarlyBird TicketTypeKind = "early_bird"
)

type TicketType struct {
	Base
	EventID       UUID           `gorm:"type:uuid;not null;index" json:"event_id"`
	Name          string         `gorm:"size:100;not null" json:"name"`
	Kind          TicketTypeKind `gorm:"size:50;not null" json:"kind"`
	Description   *string        `gorm:"type:text" json:"description,omitempty"`
	Price         int64          `gorm:"not null" json:"price"` // cents
	Currency      string         `gorm:"size:3;not null;default:'USD'" json:"currency"`
	Quantity      int            `gorm:"not null" json:"quantity"`
	SoldCount     int            `gorm:"not null;default:0" json:"sold_count"`
	MaxPerOrder   int            `gorm:"not null;default:10" json:"max_per_order"`
	SaleStartDate *time.Time     `json:"sale_start_date,omitempty"`
	SaleEndDate   *time.Time     `json:"sale_end_date,omitempty"`
	IsActive      bool           `gorm:"default:true" json:"is_active"`

	Event Event `gorm:"foreignKey:EventID" json:"-"`
}

func (TicketType) TableName() string { return "ticket_types" }

func (t *TicketType) AvailableQuantity() int {
	return t.Quantity - t.SoldCount
}

type PromoCodeType string

const (
	PromoCodePercentage PromoCodeType = "percentage"
	PromoCodeFixed      PromoCodeType = "fixed"
)

type PromoCode struct {
	Base
	Code           string        `gorm:"size:50;not null;uniqueIndex" json:"code"`
	Description    *string       `gorm:"size:255" json:"description,omitempty"`
	Type           PromoCodeType `gorm:"size:20;not null" json:"type"`
	Value          int64         `gorm:"not null" json:"value"`
	MaxUses        *int          `json:"max_uses,omitempty"`
	UsedCount      int           `gorm:"default:0" json:"used_count"`
	MinOrderAmount *int64        `json:"min_order_amount,omitempty"`
	EventID        *UUID         `gorm:"type:uuid;index" json:"event_id,omitempty"`
	ValidFrom      time.Time     `gorm:"not null" json:"valid_from"`
	ValidUntil     time.Time     `gorm:"not null" json:"valid_until"`
	IsActive       bool          `gorm:"default:true" json:"is_active"`

	Event *Event `gorm:"foreignKey:EventID" json:"-"`
}

func (PromoCode) TableName() string { return "promo_codes" }
