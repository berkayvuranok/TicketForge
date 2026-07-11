package database

import (
	"context"
	"fmt"
	"time"

	"github.com/berkayvuranok/ticketforge/configs"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

func NewRedisClient(cfg configs.RedisConfig, log *zap.Logger) (*redis.Client, error) {
	return WaitForRedisClient(cfg, log, 1, 0)
}

func WaitForRedisClient(cfg configs.RedisConfig, log *zap.Logger, maxAttempts int, interval time.Duration) (*redis.Client, error) {
	if maxAttempts < 1 {
		maxAttempts = 1
	}

	var client *redis.Client
	if cfg.URL != "" {
		opts, err := redis.ParseURL(cfg.URL)
		if err != nil {
			return nil, fmt.Errorf("parse REDIS_URL: %w", err)
		}
		client = redis.NewClient(opts)
	} else {
		client = redis.NewClient(&redis.Options{
			Addr:     cfg.Addr(),
			Password: cfg.Password,
			DB:       cfg.DB,
		})
	}

	ctx := context.Background()
	var err error

	for attempt := 1; attempt <= maxAttempts; attempt++ {
		if err = client.Ping(ctx).Err(); err == nil {
			log.Info("connected to Redis", zap.String("addr", cfg.Addr()))
			return client, nil
		}

		if attempt < maxAttempts {
			log.Warn("redis not ready, retrying",
				zap.Int("attempt", attempt),
				zap.Int("max_attempts", maxAttempts),
				zap.Error(err),
			)
			time.Sleep(interval)
		}
	}

	_ = client.Close()
	return nil, fmt.Errorf("redis not ready after %d attempts: %w", maxAttempts, err)
}
