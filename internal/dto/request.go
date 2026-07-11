package dto

type RegisterRequest struct {
	Email     string `json:"email" validate:"required,email"`
	Password  string `json:"password" validate:"required,min=8,max=72"`
	FirstName string `json:"first_name" validate:"required,min=2,max=100"`
	LastName  string `json:"last_name" validate:"required,min=2,max=100"`
	Phone     string `json:"phone" validate:"omitempty,e164"`
}

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

type ForgotPasswordRequest struct {
	Email string `json:"email" validate:"required,email"`
}

type ResetPasswordRequest struct {
	Token       string `json:"token" validate:"required"`
	NewPassword string `json:"new_password" validate:"required,min=8,max=72"`
}

type VerifyEmailRequest struct {
	Token string `json:"token" validate:"required"`
}

type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" validate:"required"`
	NewPassword     string `json:"new_password" validate:"required,min=8,max=72"`
}

type UpdateProfileRequest struct {
	FirstName string `json:"first_name" validate:"omitempty,min=2,max=100"`
	LastName  string `json:"last_name" validate:"omitempty,min=2,max=100"`
	Phone     string `json:"phone" validate:"omitempty,e164"`
}

type AuthResponse struct {
	User         UserResponse `json:"user"`
	AccessToken  string       `json:"access_token"`
	RefreshToken string       `json:"refresh_token"`
	ExpiresAt    string       `json:"expires_at"`
}

type UserResponse struct {
	ID            string  `json:"id"`
	Email         string  `json:"email"`
	FirstName     string  `json:"first_name"`
	LastName      string  `json:"last_name"`
	FullName      string  `json:"full_name"`
	Phone         *string `json:"phone,omitempty"`
	AvatarURL     *string `json:"avatar_url,omitempty"`
	Role          string  `json:"role"`
	EmailVerified bool    `json:"email_verified"`
}

type CreateOrganizationRequest struct {
	Name        string `json:"name" validate:"required,min=2,max=255"`
	Slug        string `json:"slug" validate:"required,min=2,max=255,alphanum"`
	Description string `json:"description" validate:"omitempty,max=2000"`
}

type InviteMemberRequest struct {
	Email string `json:"email" validate:"required,email"`
	Role  string `json:"role" validate:"required,oneof=admin member"`
}

type CreateVenueRequest struct {
	Name         string   `json:"name" validate:"required,min=2,max=255"`
	Description  string   `json:"description" validate:"omitempty,max=2000"`
	Capacity     int      `json:"capacity" validate:"required,min=1"`
	AddressLine1 string   `json:"address_line1" validate:"required,max=255"`
	AddressLine2 string   `json:"address_line2" validate:"omitempty,max=255"`
	City         string   `json:"city" validate:"required,max=100"`
	State        string   `json:"state" validate:"omitempty,max=100"`
	Country      string   `json:"country" validate:"required,max=100"`
	PostalCode   string   `json:"postal_code" validate:"required,max=20"`
	Latitude     *float64 `json:"latitude" validate:"omitempty"`
	Longitude    *float64 `json:"longitude" validate:"omitempty"`
}

type CreateEventRequest struct {
	VenueID     string `json:"venue_id" validate:"required,uuid"`
	CategoryID  string `json:"category_id" validate:"omitempty,uuid"`
	Title       string `json:"title" validate:"required,min=3,max=255"`
	Slug        string `json:"slug" validate:"required,min=3,max=255"`
	Description string `json:"description" validate:"required,min=10"`
	Capacity    int    `json:"capacity" validate:"required,min=1"`
	StartDate   string `json:"start_date" validate:"required"`
	EndDate     string `json:"end_date" validate:"required"`
	BannerURL   string `json:"banner_url" validate:"omitempty,url"`
}

type UpdateEventRequest struct {
	Title       *string `json:"title" validate:"omitempty,min=3,max=255"`
	Description *string `json:"description" validate:"omitempty,min=10"`
	Capacity    *int    `json:"capacity" validate:"omitempty,min=1"`
	StartDate   *string `json:"start_date" validate:"omitempty"`
	EndDate     *string `json:"end_date" validate:"omitempty"`
	BannerURL   *string `json:"banner_url" validate:"omitempty,url"`
	CategoryID  *string `json:"category_id" validate:"omitempty,uuid"`
}

type CreateTicketTypeRequest struct {
	Name          string `json:"name" validate:"required,min=2,max=100"`
	Kind          string `json:"kind" validate:"required,oneof=vip standard student early_bird"`
	Description   string `json:"description" validate:"omitempty,max=500"`
	Price         int64  `json:"price" validate:"required,min=0"`
	Currency      string `json:"currency" validate:"omitempty,len=3"`
	Quantity      int    `json:"quantity" validate:"required,min=1"`
	MaxPerOrder   int    `json:"max_per_order" validate:"omitempty,min=1,max=50"`
	SaleStartDate string `json:"sale_start_date" validate:"omitempty"`
	SaleEndDate   string `json:"sale_end_date" validate:"omitempty"`
}

type CreatePromoCodeRequest struct {
	Code           string `json:"code" validate:"required,min=3,max=50"`
	Description    string `json:"description" validate:"omitempty,max=255"`
	Type           string `json:"type" validate:"required,oneof=percentage fixed"`
	Value          int64  `json:"value" validate:"required,min=1"`
	MaxUses        *int   `json:"max_uses" validate:"omitempty,min=1"`
	MinOrderAmount *int64 `json:"min_order_amount" validate:"omitempty,min=0"`
	EventID        string `json:"event_id" validate:"omitempty,uuid"`
	ValidFrom      string `json:"valid_from" validate:"required"`
	ValidUntil     string `json:"valid_until" validate:"required"`
}

type CreateReservationRequest struct {
	EventID      string `json:"event_id" validate:"required,uuid"`
	TicketTypeID string `json:"ticket_type_id" validate:"required,uuid"`
	Quantity     int    `json:"quantity" validate:"required,min=1,max=50"`
}

type CreateOrderRequest struct {
	ReservationID string `json:"reservation_id" validate:"required,uuid"`
	PromoCode     string `json:"promo_code" validate:"omitempty"`
}

type PaymentIntentRequest struct {
	OrderID       string `json:"order_id" validate:"required,uuid"`
	PaymentMethod string `json:"payment_method" validate:"omitempty,max=50"`
}

type RefundRequest struct {
	Amount *int64 `json:"amount" validate:"omitempty,min=1"`
	Reason string `json:"reason" validate:"omitempty,max=500"`
}

type ValidateTicketRequest struct {
	TicketCode string `json:"ticket_code" validate:"required"`
}

type CheckInRequest struct {
	TicketCode string `json:"ticket_code" validate:"required"`
	DeviceInfo string `json:"device_info" validate:"omitempty,max=255"`
	Location   string `json:"location" validate:"omitempty,max=255"`
}

type EventFilterRequest struct {
	CategoryID string `form:"category_id"`
	Status     string `form:"status"`
	City       string `form:"city"`
	StartFrom  string `form:"start_from"`
	StartTo    string `form:"start_to"`
}
