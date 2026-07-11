// Package main TicketForge API
// @title TicketForge API
// @version 1.0
// @description Enterprise-grade Event Booking Platform API
// @termsOfService http://swagger.io/terms/

// @contact.name TicketForge Support
// @contact.email support@ticketforge.com

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @host localhost:8080
// @BasePath /api/v1

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Enter "Bearer {token}"
package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/berkayvuranok/ticketforge/configs"
	"github.com/berkayvuranok/ticketforge/database"
	"github.com/berkayvuranok/ticketforge/internal/entity"
	"github.com/berkayvuranok/ticketforge/internal/handler"
	"github.com/berkayvuranok/ticketforge/internal/middleware"
	"github.com/berkayvuranok/ticketforge/internal/repository"
	"github.com/berkayvuranok/ticketforge/internal/router"
	"github.com/berkayvuranok/ticketforge/internal/seed"
	"github.com/berkayvuranok/ticketforge/internal/service"
	"github.com/berkayvuranok/ticketforge/pkg/cache"
	jwtPkg "github.com/berkayvuranok/ticketforge/pkg/jwt"
	"github.com/berkayvuranok/ticketforge/pkg/logger"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func main() {
	cfg, err := configs.Load()
	if err != nil {
		panic(fmt.Sprintf("load config: %v", err))
	}

	log := logger.MustNew(cfg.App.Env)
	defer logger.Sync(log)

	db, err := database.WaitForPostgres(
		cfg.Database,
		cfg.IsDevelopment(),
		log,
		database.DefaultConnectAttempts,
		database.DefaultConnectInterval,
	)
	if err != nil {
		log.Fatal("failed to connect to database", zap.Error(err))
	}

	if err := db.AutoMigrate(entity.AllModels...); err != nil {
		log.Fatal("failed to run auto migration", zap.Error(err))
	}

	if os.Getenv("SEED_ON_START") == "true" {
		if err := seed.Run(db); err != nil {
			log.Warn("demo seed failed", zap.Error(err))
		} else {
			log.Info("demo seed completed")
		}
	}

	redisClient, err := database.WaitForRedisClient(
		cfg.Redis,
		log,
		database.DefaultConnectAttempts,
		database.DefaultConnectInterval,
	)
	if err != nil {
		log.Fatal("failed to connect to redis", zap.Error(err))
	}

	cacheClient := cache.New(redisClient)
	jwtManager := jwtPkg.NewManager(
		cfg.JWT.AccessSecret,
		cfg.JWT.RefreshSecret,
		cfg.JWT.AccessExpiry,
		cfg.JWT.RefreshExpiry,
	)

	// Repositories
	uow := repository.NewUnitOfWork(db)
	userRepo := repository.NewUserRepository(db)
	refreshRepo := repository.NewRefreshTokenRepository(db)
	emailVerifRepo := repository.NewEmailVerificationRepository(db)
	passwordRepo := repository.NewPasswordResetRepository(db)
	orgRepo := repository.NewOrganizationRepository(db)
	venueRepo := repository.NewVenueRepository(db)
	eventRepo := repository.NewEventRepository(db)
	ticketTypeRepo := repository.NewTicketTypeRepository(db)
	categoryRepo := repository.NewCategoryRepository(db)
	reservationRepo := repository.NewReservationRepository(db)
	orderRepo := repository.NewOrderRepository(db)
	paymentRepo := repository.NewPaymentRepository(db)
	promoRepo := repository.NewPromoCodeRepository(db)
	ticketRepo := repository.NewTicketRepository(db)
	checkInRepo := repository.NewCheckInRepository(db)
	notifRepo := repository.NewNotificationRepository(db)
	activityRepo := repository.NewActivityLogRepository(db)
	auditRepo := repository.NewAuditLogRepository(db)
	adminRepo := repository.NewAdminRepository(db)

	// Services
	notifService := service.NewNotificationService(notifRepo, cfg, log)
	authService := service.NewAuthService(userRepo, refreshRepo, emailVerifRepo, passwordRepo, activityRepo, notifService, jwtManager, cfg, log)
	userService := service.NewUserService(userRepo, log)
	orgService := service.NewOrganizationService(orgRepo, userRepo, notifService, log)
	venueService := service.NewVenueService(venueRepo, orgRepo, log)
	eventService := service.NewEventService(eventRepo, ticketTypeRepo, orgRepo, venueRepo, categoryRepo, auditRepo, cfg, log)
	reservationService := service.NewReservationService(reservationRepo, ticketTypeRepo, eventRepo, uow, cfg, log)
	orderService := service.NewOrderService(orderRepo, reservationRepo, promoRepo, ticketRepo, paymentRepo, ticketTypeRepo, uow, notifService, log)
	paymentService := service.NewPaymentService(paymentRepo, orderRepo, ticketRepo, uow, notifService, log)
	ticketService := service.NewTicketService(ticketRepo, checkInRepo, eventRepo, log)
	adminService := service.NewAdminService(adminRepo, log)
	promoService := service.NewPromoCodeService(promoRepo, log)

	// Handlers
	handlers := &router.Handlers{
		Auth:         handler.NewAuthHandler(authService),
		User:         handler.NewUserHandler(userService),
		Organization: handler.NewOrganizationHandler(orgService),
		Venue:        handler.NewVenueHandler(venueService),
		Event:        handler.NewEventHandler(eventService),
		Reservation:  handler.NewReservationHandler(reservationService),
		Order:        handler.NewOrderHandler(orderService),
		Payment:      handler.NewPaymentHandler(paymentService),
		Ticket:       handler.NewTicketHandler(ticketService),
		Admin:        handler.NewAdminHandler(adminService),
		Notification: handler.NewNotificationHandler(notifService),
		PromoCode:    handler.NewPromoCodeHandler(promoService),
		Health:       handler.NewHealthHandler(gormDBPinger{db: db}, cacheClient),
	}

	authMW := middleware.NewAuthMiddleware(jwtManager, log)
	rateLimiter := middleware.NewRateLimiter(cfg.RateLimit.Requests, cfg.RateLimit.Window)

	appRouter := router.New(cfg, handlers, authMW, rateLimiter, log)

	srv := &http.Server{
		Addr:         fmt.Sprintf("%s:%s", cfg.App.Host, cfg.App.Port),
		Handler:      appRouter.Engine(),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Info("starting server",
			zap.String("host", cfg.App.Host),
			zap.String("port", cfg.App.Port),
			zap.String("env", cfg.App.Env),
		)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("server error", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Error("server forced to shutdown", zap.Error(err))
	}

	if err := database.Close(db); err != nil {
		log.Error("failed to close database", zap.Error(err))
	}
	_ = redisClient.Close()

	log.Info("server stopped")
}

type gormDBPinger struct {
	db *gorm.DB
}

func (p gormDBPinger) Ping() error {
	sqlDB, err := p.db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Ping()
}
