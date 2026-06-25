// Package redis owns the raw go-redis connection to Redis. It is the only place
// that dials Redis; every other package receives the opened *redis.Client
// (usually wrapped by the sibling wrapper package). Mirrors the postgres
// connection/wrapper split so each store has one dial site and one seam.
package redis

import (
	"context"
	"fmt"
	"time"

	"email-service-app/infrastructure/config"

	goredis "github.com/redis/go-redis/v9"
)

// Open builds a *redis.Client from the supplied configuration and verifies it
// with a PING before returning. A failed ping is a hard error — the composition
// root treats Redis as a required dependency.
func Open(cfg *config.Configuration) (*goredis.Client, error) {
	rdb := goredis.NewClient(&goredis.Options{
		Addr:        fmt.Sprintf("%s:%d", cfg.Redis.Host, cfg.Redis.Port),
		Password:    cfg.Redis.Password,
		DB:          cfg.Redis.DB,
		DialTimeout: 4 * time.Second,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("redis ping failed: %w", err)
	}
	return rdb, nil
}
