// pkg/middleware/auth/auth.go
package auth_middleware

import (
	"fmt"
	"strings"

	jwt_service "email-service-app/internal/services/jwt"
	"email-service-app/pkg/storage/redis"
	"email-service-app/pkg/utils"

	"github.com/gofiber/fiber/v2"
)

// Config holds the dependencies needed by the auth middleware.
type Config struct {
	JWTService  *jwt_service.Service
	RedisClient *redis.Client
}

type middleware struct {
	jwt   *jwt_service.Service
	redis *redis.Client
}

// New returns a Fiber handler that enforces Bearer JWT authentication.
// On success it writes all user claims into c.Locals via SetUserContext.
func New(cfg *Config) fiber.Handler {
	m := &middleware{jwt: cfg.JWTService, redis: cfg.RedisClient}
	return m.authenticate
}

func (m *middleware) authenticate(c *fiber.Ctx) error {
	token, err := extractBearer(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"success": false,
			"message": "Unauthorised. Please sign in.",
		})
	}

	// Check token blacklist (logout / revoke)
	if m.isBlacklisted(token) {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"success": false,
			"message": "Token has been revoked. Please sign in again.",
		})
	}

	claims, err := m.jwt.VerifyAccessToken(token)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"success": false,
			"message": "Invalid or expired token. Please sign in again.",
		})
	}

	// Verify access token is still tracked in Redis (survives across restarts)
	if !m.isActive(claims.UserID, token) {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"success": false,
			"message": "Session not found. Please sign in again.",
		})
	}

	// Check if account has been deleted — Redis flag set at deletion time
	if m.isDeleted(claims.UserID) {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"success": false,
			"message": "Account has been deleted. Contact your administrator.",
		})
	}

	// Write all user fields into Fiber locals — handlers read these, never re-query DB
	utils.SetUserContext(c,
		claims.UserID,
		claims.Name,
		claims.Email,
		claims.IRNumber,
		claims.Rank,
		claims.IsHead,
		claims.Unit,
		claims.TaxOffice,
		claims.IsSuperAdmin,
	)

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
func (m *middleware) isBlacklisted(token string) bool {
	exists, err := m.redis.Exists(fmt.Sprintf("token:blacklist:%s", token))
	return err == nil && exists
}

// isActive checks that the access token is still registered in Redis for this user.
// Redis key: token:access:<userID>
func (m *middleware) isActive(userID, token string) bool {
	stored, err := m.redis.Get(fmt.Sprintf("token:access:%s", userID))
	return err == nil && stored == token
}

// isDeleted checks if a user:deleted:<userID> flag exists in Redis.
// This flag is written by the profile/delete handler and stays until the
// user is re-invited (which removes it).
func (m *middleware) isDeleted(userID string) bool {
	exists, err := m.redis.Exists(fmt.Sprintf("user:deleted:%s", userID))
	return err == nil && exists
}
