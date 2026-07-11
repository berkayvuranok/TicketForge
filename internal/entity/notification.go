package entity

type NotificationType string

const (
	NotificationTypeEmail NotificationType = "email"
	NotificationTypeInApp NotificationType = "in_app"
)

type NotificationStatus string

const (
	NotificationStatusPending NotificationStatus = "pending"
	NotificationStatusSent    NotificationStatus = "sent"
	NotificationStatusFailed  NotificationStatus = "failed"
	NotificationStatusRead    NotificationStatus = "read"
)

type Notification struct {
	Base
	UserID  UUID               `gorm:"type:uuid;not null;index" json:"user_id"`
	Type    NotificationType   `gorm:"size:20;not null" json:"type"`
	Title   string             `gorm:"size:255;not null" json:"title"`
	Message string             `gorm:"type:text;not null" json:"message"`
	Status  NotificationStatus `gorm:"size:20;not null;default:'pending';index" json:"status"`
	Data    *string            `gorm:"type:jsonb" json:"data,omitempty"`
	ReadAt  *Time              `json:"read_at,omitempty"`

	User User `gorm:"foreignKey:UserID" json:"-"`
}

func (Notification) TableName() string { return "notifications" }

type ActivityAction string

const (
	ActivityActionCreate ActivityAction = "create"
	ActivityActionUpdate ActivityAction = "update"
	ActivityActionDelete ActivityAction = "delete"
	ActivityActionLogin  ActivityAction = "login"
	ActivityActionLogout ActivityAction = "logout"
)

type ActivityLog struct {
	Base
	UserID     *UUID          `gorm:"type:uuid;index" json:"user_id,omitempty"`
	Action     ActivityAction `gorm:"size:50;not null;index" json:"action"`
	Resource   string         `gorm:"size:100;not null;index" json:"resource"`
	ResourceID *UUID          `gorm:"type:uuid;index" json:"resource_id,omitempty"`
	IPAddress  *string        `gorm:"size:45" json:"ip_address,omitempty"`
	UserAgent  *string        `gorm:"size:500" json:"user_agent,omitempty"`
	Metadata   *string        `gorm:"type:jsonb" json:"metadata,omitempty"`

	User *User `gorm:"foreignKey:UserID" json:"-"`
}

func (ActivityLog) TableName() string { return "activity_logs" }

type AuditLog struct {
	Base
	UserID     *UUID  `gorm:"type:uuid;index" json:"user_id,omitempty"`
	Action     string `gorm:"size:100;not null;index" json:"action"`
	EntityType string `gorm:"size:100;not null;index" json:"entity_type"`
	EntityID   UUID   `gorm:"type:uuid;not null;index" json:"entity_id"`
	OldValues  *string `gorm:"type:jsonb" json:"old_values,omitempty"`
	NewValues  *string `gorm:"type:jsonb" json:"new_values,omitempty"`
	IPAddress  *string `gorm:"size:45" json:"ip_address,omitempty"`
}

func (AuditLog) TableName() string { return "audit_logs" }
