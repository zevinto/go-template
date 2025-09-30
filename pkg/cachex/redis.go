package cachex

import (
	"context"
	"fmt"
	"go-template/pkg/configx"

	"github.com/go-redis/redis/v8"
)

// New creates a new Redis client.
func NewRedis(cfg *configx.RedisConfig) (*redis.Client, error) {
	// Create a new Redis client with the options from the configuration
	rdb := redis.NewClient(&redis.Options{
		Addr:         fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
		Password:     cfg.Password,
		DB:           cfg.DB,
		PoolSize:     cfg.PoolSize,
		MinIdleConns: cfg.MinIdleConns,
		IdleTimeout:  cfg.IdleTimeout,
	})

	// Ping the Redis server to verify the connection
	ctx := context.Background()
	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to ping redis: %w", err)
	}

	return rdb, nil
}
