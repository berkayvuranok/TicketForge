package entity

type OrgRole string

const (
	OrgRoleOwner  OrgRole = "owner"
	OrgRoleAdmin  OrgRole = "admin"
	OrgRoleMember OrgRole = "member"
)

type OrganizationStatus string

const (
	OrgStatusActive   OrganizationStatus = "active"
	OrgStatusInactive OrganizationStatus = "inactive"
)

type Organization struct {
	Base
	Name        string             `gorm:"size:255;not null" json:"name"`
	Slug        string             `gorm:"size:255;not null;uniqueIndex" json:"slug"`
	Description *string            `gorm:"type:text" json:"description,omitempty"`
	LogoURL     *string            `gorm:"size:500" json:"logo_url,omitempty"`
	Status      OrganizationStatus `gorm:"size:20;not null;default:'active'" json:"status"`
	OwnerID     UUID               `gorm:"type:uuid;not null;index" json:"owner_id"`

	Members []OrganizationMember `gorm:"foreignKey:OrganizationID" json:"members,omitempty"`
	Venues  []Venue              `gorm:"foreignKey:OrganizationID" json:"venues,omitempty"`
	Events  []Event              `gorm:"foreignKey:OrganizationID" json:"events,omitempty"`
}

func (Organization) TableName() string { return "organizations" }

type OrganizationMember struct {
	Base
	OrganizationID UUID    `gorm:"type:uuid;not null;index:idx_org_user,unique" json:"organization_id"`
	UserID         UUID    `gorm:"type:uuid;not null;index:idx_org_user,unique" json:"user_id"`
	Role           OrgRole `gorm:"size:50;not null;default:'member'" json:"role"`
	InvitedBy      *UUID   `gorm:"type:uuid" json:"invited_by,omitempty"`
	Accepted       bool    `gorm:"default:false" json:"accepted"`

	Organization Organization `gorm:"foreignKey:OrganizationID" json:"-"`
	User         User         `gorm:"foreignKey:UserID" json:"-"`
}

func (OrganizationMember) TableName() string { return "organization_members" }

type OrganizationInvite struct {
	Base
	OrganizationID UUID    `gorm:"type:uuid;not null;index" json:"organization_id"`
	Email          string  `gorm:"size:255;not null;index" json:"email"`
	Role           OrgRole `gorm:"size:50;not null;default:'member'" json:"role"`
	Token          string  `gorm:"size:255;not null;uniqueIndex" json:"-"`
	InvitedBy      UUID    `gorm:"type:uuid;not null" json:"invited_by"`
	ExpiresAt      Time    `gorm:"not null" json:"expires_at"`
	Accepted       bool    `gorm:"default:false" json:"accepted"`
}

func (OrganizationInvite) TableName() string { return "organization_invites" }

type Role struct {
	Base
	Name        string `gorm:"size:100;not null;uniqueIndex" json:"name"`
	Description string `gorm:"size:500" json:"description"`

	Permissions []Permission `gorm:"many2many:role_permissions;" json:"permissions,omitempty"`
}

func (Role) TableName() string { return "roles" }

type Permission struct {
	Base
	Name        string `gorm:"size:100;not null;uniqueIndex" json:"name"`
	Resource    string `gorm:"size:100;not null" json:"resource"`
	Action      string `gorm:"size:50;not null" json:"action"`
	Description string `gorm:"size:500" json:"description"`
}

func (Permission) TableName() string { return "permissions" }

type RolePermission struct {
	RoleID       UUID `gorm:"type:uuid;primaryKey" json:"role_id"`
	PermissionID UUID `gorm:"type:uuid;primaryKey" json:"permission_id"`
}

func (RolePermission) TableName() string { return "role_permissions" }
