package auth

import (
	"context"
	"fmt"
	"strings"

	"email-service-app/infrastructure/claims"
	"email-service-app/infrastructure/claims/useclaims"
	utils "email-service-app/infrastructure/helpers"
	"email-service-app/infrastructure/internal_services/jwt_service"

	"github.com/gofiber/fiber/v2"
	goredis "github.com/redis/go-redis/v9"
)

// Config holds the dependencies needed by the auth middleware. It takes the raw
// *redis.Client (reached via the cache wrapper's embedded handle in the
// composition root) — the blacklist/active/deleted checks are plain key lookups.
// Gate (optional) carries the config_allowed_officeids set: when GateEnabled, a
// token whose office_id is not in the set is refused with 403.
type Config struct {
	JWTService  *jwt_service.Service
	Redis       *goredis.Client
	Gate        *claims.Gate
	GateEnabled bool
}

type middleware struct {
	jwt         *jwt_service.Service
	redis       *goredis.Client
	gate        *claims.Gate
	gateEnabled bool
}

// New returns a Fiber handler that enforces Bearer JWT authentication.
// On success it writes all user claims into c.Locals via SetUserContext.
func New(cfg *Config) fiber.Handler {
	m := &middleware{jwt: cfg.JWTService, redis: cfg.Redis, gate: cfg.Gate, gateEnabled: cfg.GateEnabled}
	return m.authenticate
}

func (m *middleware) authenticate(c *fiber.Ctx) error {
	ctx := c.UserContext()

	token, err := extractBearer(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"success": false,
			"message": "Unauthorised. Please sign in.",
		})
	}

	// Check token blacklist (logout / revoke)
	if m.isBlacklisted(ctx, token) {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"success": false,
			"message": "Token has been revoked. Please sign in again.",
		})
	}

	cl, err := m.jwt.VerifyAccessToken(token)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"success": false,
			"message": "Invalid or expired token. Please sign in again.",
		})
	}

	// Verify access token is still tracked in Redis (survives across restarts)
	if !m.isActive(ctx, cl.UserID, token) {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"success": false,
			"message": "Session not found. Please sign in again.",
		})
	}

	// Check if account has been deleted — Redis flag set at deletion time
	if m.isDeleted(ctx, cl.UserID) {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"success": false,
			"message": "Account has been deleted. Contact your administrator.",
		})
	}

	// Office-id gate (config_allowed_officeids). Only enforced when explicitly
	// enabled; the Gate itself is fail-open when empty, so a not-yet-seeded table
	// never locks everyone out.
	if m.gateEnabled && m.gate != nil && !m.gate.Allow(cl.OfficeID) {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"success": false,
			"message": "Your office is not authorised to access this service.",
		})
	}

	// Write all user fields into Fiber locals — handlers read these, never re-query DB
	utils.SetUserContext(c,
		cl.UserID,
		cl.Name,
		cl.Email,
		cl.IRNumber,
		cl.Rank,
		cl.IsHead,
		cl.Unit,
		cl.TaxOffice,
		cl.IsSuperAdmin,
	)
	useclaims.SetScope(c, cl)

	return c.Next()
}

// RequireSuperAdmin returns a middleware that restricts a route to super admins only.
// Two access levels only: is_superadmin=true or false.
func RequireSuperAdmin() fiber.Handler {
	return func(c *fiber.Ctx) error {
		if !utils.GetIsSuperAdmin(c) {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"success": false,
				"message": "Super admin access required.",
			})
		}
		return c.Next()
	}
}

// ─── helpers ─────────────────────────────────────────────────────────────────

func extractBearer(c *fiber.Ctx) (string, error) {
	h := c.Get("Authorization")
	if h == "" {
		return "", fmt.Errorf("authorization header missing")
	}
	parts := strings.SplitN(h, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") {
		return "", fmt.Errorf("authorization header must be 'Bearer <token>'")
	}
	tok := strings.TrimSpace(parts[1])
	if tok == "" {
		return "", fmt.Errorf("bearer token is empty")
	}
	return tok, nil
}

// isBlacklisted checks the revocation list (written at logout).
func (m *middleware) isBlacklisted(ctx context.Context, token string) bool {
	n, err := m.redis.Exists(ctx, fmt.Sprintf("token:blacklist:%s", token)).Result()
	return err == nil && n > 0
}

// isActive checks that the access token is still registered in Redis for this user.
// Redis key: token:access:<userID>. A miss (redis.Nil) yields a non-nil error, so
// an untracked session correctly reads as inactive.
func (m *middleware) isActive(ctx context.Context, userID, token string) bool {
	stored, err := m.redis.Get(ctx, fmt.Sprintf("token:access:%s", userID)).Result()
	return err == nil && stored == token
}

// isDeleted checks if a user:deleted:<userID> flag exists in Redis.
// This flag is written by the profile/delete handler and stays until the
// user is re-invited (which removes it).
func (m *middleware) isDeleted(ctx context.Context, userID string) bool {
	n, err := m.redis.Exists(ctx, fmt.Sprintf("user:deleted:%s", userID)).Result()
	return err == nil && n > 0
}
