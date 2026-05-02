// pkg/middleware/ratelimit/ratelimit.go
package ratelimit_middleware

import (
	"fmt"
	"strconv"
	"time"

	"email-service-app/pkg/storage/redis"
	"email-service-app/pkg/utils"

	"github.com/gofiber/fiber/v2"
)

// Limiter defines a single rate-limit policy.
type Limiter struct {
	// Max requests allowed in the window
	Max int
	// Window is the rolling time window
	Window time.Duration
	// Label is shown in error messages and X-RateLimit-Policy header
	Label string
}

// New returns a Fiber rate-limit middleware for the given policy.
// Key is per-IP for unauthenticated requests; per-user-ID after authentication.
func New(r *redis.Client, limiter Limiter) fiber.Handler {
	return func(c *fiber.Ctx) error {
		key := bucketKey(c, limiter)
		n, err := count(r, key)
		if err != nil {
			// Redis unavailable — fail open so a Redis blip doesn't lock everyone out
			return c.Next()
		}

		c.Set("X-RateLimit-Limit", strconv.Itoa(limiter.Max))
		c.Set("X-RateLimit-Remaining", strconv.Itoa(max0(limiter.Max-n-1)))
		c.Set("X-RateLimit-Policy", limiter.Label)

		if n >= limiter.Max {
			c.Set("X-RateLimit-Remaining", "0")
			resetIn := resetSeconds(r, key, limiter.Window)
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"success":     false,
				"message":     fmt.Sprintf("Rate limit exceeded (%s). Retry in %ds.", limiter.Label, resetIn),
				"retry_after": resetIn,
			})
		}

		incr(r, key, limiter.Window)
		return c.Next()
	}
}

// ─── Pre-built limiters ───────────────────────────────────────────────────────

// AuthLimiter is for public auth endpoints (SSO initiate/callback, token refresh).
// Strict: 150 requests per hour per IP — matches the mock's loginAPILimiter.
func AuthLimiter(r *redis.Client) fiber.Handler {
	return New(r, Limiter{Max: 150, Window: time.Hour, Label: "authAPIRequestsLimiter"})
}

// APILimiter is for all authenticated API endpoints.
// Generous: 5000 requests per hour per user — matches the mock's authAPILimiter.
func APILimiter(r *redis.Client) fiber.Handler {
	return New(r, Limiter{Max: 5000, Window: time.Hour, Label: "authAPIRequestsLimiter"})
}

// UploadLimiter is for attachment upload endpoints.
// Tighter: prevents abuse of the large-payload route.
func UploadLimiter(r *redis.Client) fiber.Handler {
	return New(r, Limiter{Max: 60, Window: time.Hour, Label: "uploadRateLimiter"})
}

// DispatchLimiter is for /send-email/dispatch — one campaign per 10 seconds per user.
func DispatchLimiter(r *redis.Client) fiber.Handler {
	return New(r, Limiter{Max: 6, Window: time.Minute, Label: "dispatchRateLimiter"})
}

// ─── bucket helpers ───────────────────────────────────────────────────────────

func bucketKey(c *fiber.Ctx, l Limiter) string {
	// Use user ID after auth, IP before
	if uid := utils.GetUserID(c); uid != "" {
		return fmt.Sprintf("rl:%s:user:%s:%s", l.Label, uid, windowSlot(l.Window))
	}
	return fmt.Sprintf("rl:%s:ip:%s:%s", l.Label, c.IP(), windowSlot(l.Window))
}

// windowSlot returns a string representing the current time bucket.
// This makes the rate limit a rolling fixed-window counter.
func windowSlot(d time.Duration) string {
	slot := time.Now().Truncate(d).Unix()
	return strconv.FormatInt(slot, 10)
}

func count(r *redis.Client, key string) (int, error) {
	v, err := r.Get(key)
	if err != nil || v == "" {
		return 0, err
	}
	n, _ := strconv.Atoi(v)
	return n, nil
}

func incr(r *redis.Client, key string, d time.Duration) {
	n, _ := r.Incr(key)
	if n == 1 {
		r.Expire(key, d) //nolint:errcheck
	}
}

func resetSeconds(r *redis.Client, key string, d time.Duration) int {
	ttl, err := r.TTL(key)
	if err != nil || ttl <= 0 {
		return int(d.Seconds())
	}
	return int(ttl.Seconds())
}

func max0(n int) int {
	if n < 0 {
		return 0
	}
	return n
}
