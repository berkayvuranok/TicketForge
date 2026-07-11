package router

import (
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"github.com/berkayvuranok/ticketforge/configs"
	"github.com/berkayvuranok/ticketforge/internal/entity"
	"github.com/berkayvuranok/ticketforge/internal/handler"
	"github.com/berkayvuranok/ticketforge/internal/middleware"
	"go.uber.org/zap"
)

type Handlers struct {
	Auth         *handler.AuthHandler
	User         *handler.UserHandler
	Organization *handler.OrganizationHandler
	Venue        *handler.VenueHandler
	Event        *handler.EventHandler
	Reservation  *handler.ReservationHandler
	Order        *handler.OrderHandler
	Payment      *handler.PaymentHandler
	Ticket       *handler.TicketHandler
	Admin        *handler.AdminHandler
	Notification *handler.NotificationHandler
	PromoCode    *handler.PromoCodeHandler
	Health       *handler.HealthHandler
}

type Router struct {
	engine *gin.Engine
}

func New(cfg *configs.Config, handlers *Handlers, authMW *middleware.AuthMiddleware, rateLimiter *middleware.RateLimiter, log *zap.Logger) *Router {
	if cfg.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}

	engine := gin.New()
	engine.Use(middleware.Recovery(log))
	engine.Use(middleware.RequestLogger(log))
	engine.Use(middleware.SecureHeaders())
	engine.Use(middleware.CORS(cfg.CORS.AllowedOrigins))
	engine.Use(rateLimiter.Middleware())

	r := &Router{engine: engine}
	r.setupRoutes(cfg, handlers, authMW)
	return r
}

func (r *Router) setupRoutes(cfg *configs.Config, h *Handlers, auth *middleware.AuthMiddleware) {
	r.engine.GET("/health", h.Health.Health)

	if cfg.Metrics.Enabled {
		r.engine.GET("/metrics", gin.WrapH(promhttp.Handler()))
	}

	r.engine.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	v1 := r.engine.Group("/api/v1")
	{
		authGroup := v1.Group("/auth")
		{
			authGroup.POST("/register", h.Auth.Register)
			authGroup.POST("/login", h.Auth.Login)
			authGroup.POST("/refresh", h.Auth.RefreshToken)
			authGroup.POST("/verify-email", h.Auth.VerifyEmail)
			authGroup.POST("/forgot-password", h.Auth.ForgotPassword)
			authGroup.POST("/reset-password", h.Auth.ResetPassword)
			authGroup.POST("/logout", auth.Authenticate(), h.Auth.Logout)
		}

		v1.GET("/events", h.Event.List)
		v1.GET("/events/search", h.Event.Search)
		v1.GET("/events/:id", h.Event.GetByID)
		v1.GET("/categories", h.Event.ListCategories)

		protected := v1.Group("")
		protected.Use(auth.Authenticate())
		{
			users := protected.Group("/users")
			{
				users.GET("/me", h.User.GetProfile)
				users.PUT("/me", h.User.UpdateProfile)
				users.PUT("/me/password", h.User.ChangePassword)
				users.POST("/me/avatar", h.User.UploadAvatar)
			}

			orgs := protected.Group("/organizations")
			{
				orgs.POST("", h.Organization.Create)
				orgs.GET("", h.Organization.List)
				orgs.POST("/:id/invites", h.Organization.InviteMember)
				orgs.POST("/:id/venues", h.Venue.Create)
				orgs.GET("/:id/venues", h.Venue.List)
				orgs.POST("/:id/events", h.Event.Create)
			}

			protected.GET("/venues/:id", h.Venue.GetByID)

			events := protected.Group("/events")
			{
				events.PUT("/:id", h.Event.Update)
				events.POST("/:id/publish", h.Event.Publish)
				events.POST("/:id/cancel", h.Event.Cancel)
				events.POST("/:id/ticket-types", h.Event.CreateTicketType)
			}

			protected.POST("/reservations", h.Reservation.Create)

			orders := protected.Group("/orders")
			{
				orders.POST("", h.Order.Create)
				orders.GET("", h.Order.List)
				orders.GET("/:id", h.Order.GetByID)
			}

			payments := protected.Group("/payments")
			{
				payments.POST("/intent", h.Payment.CreateIntent)
				payments.POST("/:intentId/confirm", h.Payment.Confirm)
			}

			tickets := protected.Group("/tickets")
			{
				tickets.GET("", h.Ticket.List)
				tickets.GET("/:id/qr", h.Ticket.GetQRCode)
				tickets.POST("/validate", h.Ticket.Validate)
				tickets.POST("/check-in", h.Ticket.CheckIn)
			}

			notifications := protected.Group("/notifications")
			{
				notifications.GET("", h.Notification.List)
				notifications.PUT("/:id/read", h.Notification.MarkAsRead)
				notifications.PUT("/read-all", h.Notification.MarkAllAsRead)
			}

			admin := protected.Group("/admin")
			admin.Use(middleware.RequireRoles(entity.RoleAdmin, entity.RoleSuperAdmin))
			{
				admin.GET("/dashboard", h.Admin.Dashboard)
				admin.GET("/revenue", h.Admin.Revenue)
				admin.GET("/top-events", h.Admin.TopEvents)
				admin.GET("/analytics/users", h.Admin.UserAnalytics)
				admin.POST("/promo-codes", h.PromoCode.Create)
				admin.POST("/payments/:id/refund", h.Payment.Refund)
			}
		}
	}

	mountStatic(r.engine)
}

func (r *Router) Engine() *gin.Engine {
	return r.engine
}
