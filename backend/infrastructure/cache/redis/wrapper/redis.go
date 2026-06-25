// Package redis is the thin wrapper over the raw go-redis client. Feature cache
// adapters (e.g. internal_services/template_cache) depend on *Cache rather than
// the raw handle, so we have one seam for the small, app-shaped method surface —
// context-aware, nil-tolerant, and swallowing redis.Nil into a clean miss.
//
// The raw *redis.Client is embedded, so its full native API is still promoted
// (callers that need it reach it via Cache.Client); the convenience methods only
// cover the read-through/eviction shape the ported features use.
package redis

import (
	"context"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

// Cache embeds the raw *redis.Client, promoting its native API while adding the
// app-shaped convenience methods.
type Cache struct {
	*goredis.Client
}

// Wrap adopts an already-opened *redis.Client.
func Wrap(c *goredis.Client) *Cache {
	return &Cache{Client: c}
}

// Read returns the value at key, or "" on a miss (redis.Nil is swallowed into a
// clean miss). Any other error is surfaced. Nil-tolerant.
func (c *Cache) Read(ctx context.Context, key string) (string, error) {
	if c == nil || c.Client == nil {
		return "", nil
	}
	val, err := c.Get(ctx, key).Result()
	if err == goredis.Nil {
		return "", nil
	}
	return val, err
}

// PutWithTTL sets key=val with ttl (0 = no expiry). Nil-tolerant.
func (c *Cache) PutWithTTL(ctx context.Context, key, val string, ttl time.Duration) error {
	if c == nil || c.Client == nil {
		return nil
	}
	return c.Set(ctx, key, val, ttl).Err()
}

// Drop deletes the given keys. Nil-tolerant.
func (c *Cache) Drop(ctx context.Context, keys ...string) error {
	if c == nil || c.Client == nil {
		return nil
	}
	return c.Del(ctx, keys...).Err()
}
