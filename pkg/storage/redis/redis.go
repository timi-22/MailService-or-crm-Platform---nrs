// pkg/storage/redis/redis.go

package redis

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"email-service-app/pkg/config"

	goredis "github.com/redis/go-redis/v9"
)

// Client wraps go-redis and exposes only the methods the application needs.
type Client struct {
	rdb *goredis.Client
	ctx context.Context
}

// PubSub wraps a go-redis pub/sub subscription.
type PubSub struct {
	ps *goredis.PubSub
}

func (p *PubSub) Channel() <-chan *goredis.Message { return p.ps.Channel() }
func (p *PubSub) Close() error                     { return p.ps.Close() }

// Z is a sorted-set member with a score.
type Z struct {
	Score  float64
	Member interface{}
}

// ZMember is returned from ZRange with optional score.
type ZMember struct {
	Member string
	Score  float64
}

// InitRedis builds a Client from the application config.
func InitRedis() (*Client, error) {
	cfg := config.GetConfig()
	rdb := goredis.NewClient(&goredis.Options{
		Addr:     fmt.Sprintf("%s:%d", cfg.Redis.Host, cfg.Redis.Port),
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})
	ctx := context.Background()
	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("redis ping failed: %w", err)
	}
	return &Client{rdb: rdb, ctx: ctx}, nil
}

// ─── Basic K/V ───────────────────────────────────────────────────────────────

func (c *Client) Get(key string) (string, error) {
	val, err := c.rdb.Get(c.ctx, key).Result()
	if err == goredis.Nil {
		return "", nil
	}
	return val, err
}

func (c *Client) Set(key, value string) error {
	return c.rdb.Set(c.ctx, key, value, 0).Err()
}

func (c *Client) SetEx(key, value string, expiry interface{}) error {
	var d time.Duration
	switch v := expiry.(type) {
	case time.Duration:
		d = v
	case int:
		d = time.Duration(v) * time.Second
	case int64:
		d = time.Duration(v) * time.Second
	}
	return c.rdb.Set(c.ctx, key, value, d).Err()
}

func (c *Client) Del(keys ...string) error {
	return c.rdb.Del(c.ctx, keys...).Err()
}

func (c *Client) Exists(key string) (bool, error) {
	n, err := c.rdb.Exists(c.ctx, key).Result()
	return n > 0, err
}

func (c *Client) Expire(key string, d time.Duration) error {
	return c.rdb.Expire(c.ctx, key, d).Err()
}

func (c *Client) TTL(key string) (time.Duration, error) {
	return c.rdb.TTL(c.ctx, key).Result()
}

func (c *Client) Incr(key string) (int, error) {
	n, err := c.rdb.Incr(c.ctx, key).Result()
	return int(n), err
}

// ─── Pub/Sub ─────────────────────────────────────────────────────────────────

func (c *Client) Publish(channel, message string) error {
	return c.rdb.Publish(c.ctx, channel, message).Err()
}

func (c *Client) Subscribe(channels ...string) *PubSub {
	return &PubSub{ps: c.rdb.Subscribe(c.ctx, channels...)}
}

// ─── Sorted sets ─────────────────────────────────────────────────────────────

func (c *Client) ZAdd(key string, z *Z) error {
	return c.rdb.ZAdd(c.ctx, key, goredis.Z{Score: z.Score, Member: z.Member}).Err()
}

func (c *Client) ZCard(key string) (int, error) {
	n, err := c.rdb.ZCard(c.ctx, key).Result()
	return int(n), err
}

func (c *Client) ZRemRangeByScore(key, min, max string) error {
	return c.rdb.ZRemRangeByScore(c.ctx, key, min, max).Err()
}

func (c *Client) ZRange(key string, start, stop int64, withScores bool) ([]ZMember, error) {
	if withScores {
		res, err := c.rdb.ZRangeWithScores(c.ctx, key, start, stop).Result()
		if err != nil {
			return nil, err
		}
		out := make([]ZMember, len(res))
		for i, z := range res {
			out[i] = ZMember{Member: fmt.Sprintf("%v", z.Member), Score: z.Score}
		}
		return out, nil
	}
	res, err := c.rdb.ZRange(c.ctx, key, start, stop).Result()
	if err != nil {
		return nil, err
	}
	out := make([]ZMember, len(res))
	for i, m := range res {
		out[i] = ZMember{Member: m}
	}
	return out, nil
}

func (c *Client) Close() error { return c.rdb.Close() }

// intFromString is a helper kept for completeness.
func intFromString(s string) int { n, _ := strconv.Atoi(s); return n }
