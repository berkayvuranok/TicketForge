package database

import (
	"fmt"
	"time"

	"github.com/berkayvuranok/ticketforge/configs"
	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

const (
	DefaultConnectAttempts = 30
	DefaultConnectInterval = 2 * time.Second
)

func NewPostgres(cfg configs.DatabaseConfig, isDev bool, log *zap.Logger) (*gorm.DB, error) {
	return WaitForPostgres(cfg, isDev, log, 1, 0)
}

func WaitForPostgres(cfg configs.DatabaseConfig, isDev bool, log *zap.Logger, maxAttempts int, interval time.Duration) (*gorm.DB, error) {
	if maxAttempts < 1 {
		maxAttempts = 1
	}

	logLevel := gormlogger.Warn
	if isDev {
		logLevel = gormlogger.Info
	}

	var db *gorm.DB
	var err error

	for attempt := 1; attempt <= maxAttempts; attempt++ {
		db, err = gorm.Open(postgres.Open(cfg.DSN()), &gorm.Config{
			Logger:                 gormlogger.Default.LogMode(logLevel),
			SkipDefaultTransaction: true,
			PrepareStmt:            true,
		})
		if err == nil {
			pingErr := Ping(db)
			if pingErr == nil {
				if poolErr := configurePool(db, cfg); poolErr != nil {
					return nil, poolErr
				}

				log.Info("connected to PostgreSQL",
					zap.String("host", cfg.Host),
					zap.String("database", cfg.Name),
				)
				return db, nil
			}
			err = fmt.Errorf("ping postgres: %w", pingErr)
			_ = Close(db)
			db = nil
		} else {
			err = fmt.Errorf("connect to postgres: %w", err)
		}

		if attempt < maxAttempts {
			log.Warn("postgres not ready, retrying",
				zap.Int("attempt", attempt),
				zap.Int("max_attempts", maxAttempts),
				zap.Error(err),
			)
			time.Sleep(interval)
		}
	}

	return nil, fmt.Errorf("database not ready after %d attempts: %w", maxAttempts, err)
}

func configurePool(db *gorm.DB, cfg configs.DatabaseConfig) error {
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("get sql db: %w", err)
	}

	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(cfg.ConnMaxLifetime)
	return nil
}

func Ping(db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Ping()
}

func Close(db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

// WaitForDB is deprecated; use WaitForPostgres instead.
func WaitForDB(cfg configs.DatabaseConfig, maxAttempts int, interval time.Duration) (*gorm.DB, error) {
	return WaitForPostgres(cfg, false, zap.NewNop(), maxAttempts, interval)
}
