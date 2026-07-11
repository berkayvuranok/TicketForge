package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/berkayvuranok/ticketforge/internal/domain"
	"github.com/berkayvuranok/ticketforge/internal/dto"
	"github.com/berkayvuranok/ticketforge/internal/entity"
	"github.com/berkayvuranok/ticketforge/internal/middleware"
	"github.com/berkayvuranok/ticketforge/internal/service"
	"github.com/berkayvuranok/ticketforge/internal/validator"
	"github.com/berkayvuranok/ticketforge/pkg/pagination"
	"github.com/berkayvuranok/ticketforge/pkg/response"
)

type EventHandler struct {
	eventService *service.EventService
}

func NewEventHandler(eventService *service.EventService) *EventHandler {
	return &EventHandler{eventService: eventService}
}

func (h *EventHandler) Create(c *gin.Context) {
	orgID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.ValidationError(c, "Invalid organization ID", nil)
		return
	}

	var req dto.CreateEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, "Invalid request", err.Error())
		return
	}
	if errors := validator.Validate(req); errors != nil {
		response.ValidationError(c, "Validation failed", errors)
		return
	}

	userID := middleware.GetUserID(c)
	result, err := h.eventService.Create(c.Request.Context(), orgID, userID, req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "Event created successfully", result)
}

func (h *EventHandler) Update(c *gin.Context) {
	eventID, _ := uuid.Parse(c.Param("id"))
	var req dto.UpdateEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, "Invalid request", err.Error())
		return
	}

	userID := middleware.GetUserID(c)
	result, err := h.eventService.Update(c.Request.Context(), eventID, userID, req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Event updated successfully", result)
}

func (h *EventHandler) Publish(c *gin.Context) {
	eventID, _ := uuid.Parse(c.Param("id"))
	userID := middleware.GetUserID(c)
	result, err := h.eventService.Publish(c.Request.Context(), eventID, userID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Event published successfully", result)
}

func (h *EventHandler) Cancel(c *gin.Context) {
	eventID, _ := uuid.Parse(c.Param("id"))
	userID := middleware.GetUserID(c)
	result, err := h.eventService.Cancel(c.Request.Context(), eventID, userID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Event cancelled successfully", result)
}

func (h *EventHandler) GetByID(c *gin.Context) {
	eventID, _ := uuid.Parse(c.Param("id"))
	result, err := h.eventService.GetByID(c.Request.Context(), eventID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Event retrieved", result)
}

func (h *EventHandler) List(c *gin.Context) {
	params := pagination.FromContext(c)
	filters := domain.EventFilters{}

	if status := c.Query("status"); status != "" {
		s := entity.EventStatus(status)
		filters.Status = &s
	}
	if catID := c.Query("category_id"); catID != "" {
		id, _ := uuid.Parse(catID)
		filters.CategoryID = &id
	}
	if city := c.Query("city"); city != "" {
		filters.City = &city
	}

	events, meta, err := h.eventService.List(c.Request.Context(), filters, params)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.SuccessWithMeta(c, 200, "Events retrieved", events, meta)
}

func (h *EventHandler) Search(c *gin.Context) {
	query := c.Query("q")
	if query == "" {
		response.ValidationError(c, "Search query required", nil)
		return
	}

	params := pagination.FromContext(c)
	events, meta, err := h.eventService.Search(c.Request.Context(), query, params)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.SuccessWithMeta(c, 200, "Search results", events, meta)
}

func (h *EventHandler) CreateTicketType(c *gin.Context) {
	eventID, _ := uuid.Parse(c.Param("id"))
	var req dto.CreateTicketTypeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, "Invalid request", err.Error())
		return
	}

	userID := middleware.GetUserID(c)
	result, err := h.eventService.CreateTicketType(c.Request.Context(), eventID, userID, req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "Ticket type created", result)
}

func (h *EventHandler) ListCategories(c *gin.Context) {
	categories, err := h.eventService.ListCategories(c.Request.Context())
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Categories retrieved", categories)
}

type OrganizationHandler struct {
	orgService *service.OrganizationService
}

func NewOrganizationHandler(orgService *service.OrganizationService) *OrganizationHandler {
	return &OrganizationHandler{orgService: orgService}
}

func (h *OrganizationHandler) Create(c *gin.Context) {
	var req dto.CreateOrganizationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, "Invalid request", err.Error())
		return
	}

	userID := middleware.GetUserID(c)
	result, err := h.orgService.Create(c.Request.Context(), userID, req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "Organization created", result)
}

func (h *OrganizationHandler) List(c *gin.Context) {
	userID := middleware.GetUserID(c)
	params := pagination.FromContext(c)
	orgs, meta, err := h.orgService.List(c.Request.Context(), userID, params)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.SuccessWithMeta(c, 200, "Organizations retrieved", orgs, meta)
}

func (h *OrganizationHandler) InviteMember(c *gin.Context) {
	orgID, _ := uuid.Parse(c.Param("id"))
	var req dto.InviteMemberRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, "Invalid request", err.Error())
		return
	}

	userID := middleware.GetUserID(c)
	if err := h.orgService.InviteMember(c.Request.Context(), orgID, userID, req); err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Invitation sent", nil)
}

type VenueHandler struct {
	venueService *service.VenueService
}

func NewVenueHandler(venueService *service.VenueService) *VenueHandler {
	return &VenueHandler{venueService: venueService}
}

func (h *VenueHandler) Create(c *gin.Context) {
	orgID, _ := uuid.Parse(c.Param("id"))
	var req dto.CreateVenueRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, "Invalid request", err.Error())
		return
	}

	userID := middleware.GetUserID(c)
	result, err := h.venueService.Create(c.Request.Context(), orgID, userID, req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "Venue created", result)
}

func (h *VenueHandler) GetByID(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	result, err := h.venueService.GetByID(c.Request.Context(), id)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Venue retrieved", result)
}

func (h *VenueHandler) List(c *gin.Context) {
	orgID, _ := uuid.Parse(c.Param("id"))
	params := pagination.FromContext(c)
	venues, meta, err := h.venueService.List(c.Request.Context(), orgID, params)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.SuccessWithMeta(c, 200, "Venues retrieved", venues, meta)
}

type ReservationHandler struct {
	reservationService *service.ReservationService
}

func NewReservationHandler(reservationService *service.ReservationService) *ReservationHandler {
	return &ReservationHandler{reservationService: reservationService}
}

func (h *ReservationHandler) Create(c *gin.Context) {
	var req dto.CreateReservationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, "Invalid request", err.Error())
		return
	}

	userID := middleware.GetUserID(c)
	result, err := h.reservationService.Create(c.Request.Context(), userID, req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "Reservation created successfully", result)
}

type OrderHandler struct {
	orderService *service.OrderService
}

func NewOrderHandler(orderService *service.OrderService) *OrderHandler {
	return &OrderHandler{orderService: orderService}
}

func (h *OrderHandler) Create(c *gin.Context) {
	var req dto.CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, "Invalid request", err.Error())
		return
	}

	userID := middleware.GetUserID(c)
	result, err := h.orderService.CreateFromReservation(c.Request.Context(), userID, req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "Order created successfully", result)
}

func (h *OrderHandler) GetByID(c *gin.Context) {
	orderID, _ := uuid.Parse(c.Param("id"))
	userID := middleware.GetUserID(c)
	result, err := h.orderService.GetByID(c.Request.Context(), userID, orderID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Order retrieved", result)
}

func (h *OrderHandler) List(c *gin.Context) {
	userID := middleware.GetUserID(c)
	params := pagination.FromContext(c)
	orders, meta, err := h.orderService.List(c.Request.Context(), userID, params)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.SuccessWithMeta(c, 200, "Orders retrieved", orders, meta)
}

type PaymentHandler struct {
	paymentService *service.PaymentService
}

func NewPaymentHandler(paymentService *service.PaymentService) *PaymentHandler {
	return &PaymentHandler{paymentService: paymentService}
}

func (h *PaymentHandler) CreateIntent(c *gin.Context) {
	var req dto.PaymentIntentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, "Invalid request", err.Error())
		return
	}

	userID := middleware.GetUserID(c)
	result, err := h.paymentService.CreateIntent(c.Request.Context(), userID, req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "Payment intent created", result)
}

func (h *PaymentHandler) Confirm(c *gin.Context) {
	intentID := c.Param("intentId")
	result, err := h.paymentService.ConfirmPayment(c.Request.Context(), intentID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Payment confirmed", result)
}

func (h *PaymentHandler) Refund(c *gin.Context) {
	paymentID, _ := uuid.Parse(c.Param("id"))
	var req dto.RefundRequest
	_ = c.ShouldBindJSON(&req)

	result, err := h.paymentService.Refund(c.Request.Context(), paymentID, req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Refund processed", result)
}

type TicketHandler struct {
	ticketService *service.TicketService
}

func NewTicketHandler(ticketService *service.TicketService) *TicketHandler {
	return &TicketHandler{ticketService: ticketService}
}

func (h *TicketHandler) Validate(c *gin.Context) {
	var req dto.ValidateTicketRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, "Invalid request", err.Error())
		return
	}

	result, err := h.ticketService.Validate(c.Request.Context(), req.TicketCode)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Ticket validated", result)
}

func (h *TicketHandler) CheckIn(c *gin.Context) {
	var req dto.CheckInRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, "Invalid request", err.Error())
		return
	}

	scannerID := middleware.GetUserID(c)
	result, err := h.ticketService.CheckIn(c.Request.Context(), scannerID, req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Check-in successful", result)
}

func (h *TicketHandler) GetQRCode(c *gin.Context) {
	ticketID, _ := uuid.Parse(c.Param("id"))
	userID := middleware.GetUserID(c)
	result, err := h.ticketService.GetQRCode(c.Request.Context(), userID, ticketID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "QR code generated", result)
}

func (h *TicketHandler) List(c *gin.Context) {
	userID := middleware.GetUserID(c)
	params := pagination.FromContext(c)
	tickets, meta, err := h.ticketService.ListByUser(c.Request.Context(), userID, params)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.SuccessWithMeta(c, 200, "Tickets retrieved", tickets, meta)
}

type AdminHandler struct {
	adminService *service.AdminService
}

func NewAdminHandler(adminService *service.AdminService) *AdminHandler {
	return &AdminHandler{adminService: adminService}
}

func (h *AdminHandler) Dashboard(c *gin.Context) {
	stats, err := h.adminService.Dashboard(c.Request.Context())
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Dashboard stats retrieved", stats)
}

func (h *AdminHandler) Revenue(c *gin.Context) {
	period := c.DefaultQuery("period", "monthly")
	stats, err := h.adminService.Revenue(c.Request.Context(), period)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Revenue stats retrieved", stats)
}

func (h *AdminHandler) TopEvents(c *gin.Context) {
	stats, err := h.adminService.TopEvents(c.Request.Context(), 10)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Top events retrieved", stats)
}

func (h *AdminHandler) UserAnalytics(c *gin.Context) {
	stats, err := h.adminService.UserAnalytics(c.Request.Context())
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "User analytics retrieved", stats)
}

type NotificationHandler struct {
	notifService *service.NotificationService
}

func NewNotificationHandler(notifService *service.NotificationService) *NotificationHandler {
	return &NotificationHandler{notifService: notifService}
}

func (h *NotificationHandler) List(c *gin.Context) {
	userID := middleware.GetUserID(c)
	params := pagination.FromContext(c)
	notifications, meta, err := h.notifService.List(c.Request.Context(), userID, params)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.SuccessWithMeta(c, 200, "Notifications retrieved", notifications, meta)
}

func (h *NotificationHandler) MarkAsRead(c *gin.Context) {
	notifID, _ := uuid.Parse(c.Param("id"))
	userID := middleware.GetUserID(c)
	if err := h.notifService.MarkAsRead(c.Request.Context(), userID, notifID); err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Notification marked as read", nil)
}

func (h *NotificationHandler) MarkAllAsRead(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if err := h.notifService.MarkAllAsRead(c.Request.Context(), userID); err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "All notifications marked as read", nil)
}

type PromoCodeHandler struct {
	promoService *service.PromoCodeService
}

func NewPromoCodeHandler(promoService *service.PromoCodeService) *PromoCodeHandler {
	return &PromoCodeHandler{promoService: promoService}
}

func (h *PromoCodeHandler) Create(c *gin.Context) {
	var req dto.CreatePromoCodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, "Invalid request", err.Error())
		return
	}

	result, err := h.promoService.Create(c.Request.Context(), req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "Promo code created", result)
}
