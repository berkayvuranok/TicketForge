package entity

type VenueStatus string

const (
	VenueStatusActive   VenueStatus = "active"
	VenueStatusInactive VenueStatus = "inactive"
)

type Venue struct {
	Base
	OrganizationID UUID        `gorm:"type:uuid;not null;index" json:"organization_id"`
	Name           string      `gorm:"size:255;not null" json:"name"`
	Description    *string     `gorm:"type:text" json:"description,omitempty"`
	Capacity       int         `gorm:"not null;default:0" json:"capacity"`
	AddressLine1   string      `gorm:"size:255;not null" json:"address_line1"`
	AddressLine2   *string     `gorm:"size:255" json:"address_line2,omitempty"`
	City           string      `gorm:"size:100;not null;index" json:"city"`
	State          *string     `gorm:"size:100" json:"state,omitempty"`
	Country        string      `gorm:"size:100;not null" json:"country"`
	PostalCode     string      `gorm:"size:20;not null" json:"postal_code"`
	Latitude       *float64    `json:"latitude,omitempty"`
	Longitude      *float64    `json:"longitude,omitempty"`
	Status         VenueStatus `gorm:"size:20;not null;default:'active'" json:"status"`

	Organization Organization `gorm:"foreignKey:OrganizationID" json:"-"`
	Images       []VenueImage `gorm:"foreignKey:VenueID" json:"images,omitempty"`
	Events       []Event      `gorm:"foreignKey:VenueID" json:"events,omitempty"`
}

func (Venue) TableName() string { return "venues" }

type VenueImage struct {
	Base
	VenueID  UUID   `gorm:"type:uuid;not null;index" json:"venue_id"`
	URL      string `gorm:"size:500;not null" json:"url"`
	IsPrimary bool  `gorm:"default:false" json:"is_primary"`
	SortOrder int   `gorm:"default:0" json:"sort_order"`
}

func (VenueImage) TableName() string { return "venue_images" }
