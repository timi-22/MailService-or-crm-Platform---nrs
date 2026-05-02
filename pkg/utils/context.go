// pkg/utils/context.go
package utils

import (
	"crypto/rand"
	"encoding/hex"

	"github.com/gofiber/fiber/v2"
)

// Fiber locals keys — unexported so only this package writes them.
const (
	localUserID       = "user_id"
	localUserEmail    = "user_email"
	localUserName     = "user_name"
	localUserIRNo     = "user_ir_no"
	localUserRank     = "user_rank"
	localUserIsHead   = "user_is_head"
	localUserUnit     = "user_unit"
	localUserTaxOffice = "user_tax_office"
	localIsSuperAdmin = "is_superadmin"
)

// SetUserContext writes all user claims into Fiber locals.
// Called once by the auth middleware after token verification.
func SetUserContext(c *fiber.Ctx, userID, name, email, irNo, rank, isHead, unit, taxOffice string, isSuperAdmin bool) {
	c.Locals(localUserID, userID)
	c.Locals(localUserEmail, email)
	c.Locals(localUserName, name)
	c.Locals(localUserIRNo, irNo)
	c.Locals(localUserRank, rank)
	c.Locals(localUserIsHead, isHead)
	c.Locals(localUserUnit, unit)
	c.Locals(localUserTaxOffice, taxOffice)
	c.Locals(localIsSuperAdmin, isSuperAdmin)
}

func GetUserID(c *fiber.Ctx) string {
	if v := c.Locals(localUserID); v != nil { return v.(string) }
	return ""
}

func GetUserEmail(c *fiber.Ctx) string {
	if v := c.Locals(localUserEmail); v != nil { return v.(string) }
	return ""
}

func GetUserName(c *fiber.Ctx) string {
	if v := c.Locals(localUserName); v != nil { return v.(string) }
	return ""
}

func GetUserIRNo(c *fiber.Ctx) string {
	if v := c.Locals(localUserIRNo); v != nil { return v.(string) }
	return ""
}

func GetUserRank(c *fiber.Ctx) string {
	if v := c.Locals(localUserRank); v != nil { return v.(string) }
	return ""
}

func GetUserIsHead(c *fiber.Ctx) string {
	if v := c.Locals(localUserIsHead); v != nil { return v.(string) }
	return "NO"
}

func GetUserUnit(c *fiber.Ctx) string {
	if v := c.Locals(localUserUnit); v != nil { return v.(string) }
	return ""
}

func GetUserTaxOffice(c *fiber.Ctx) string {
	if v := c.Locals(localUserTaxOffice); v != nil { return v.(string) }
	return ""
}

// GetIsSuperAdmin returns true only if the authenticated user is a super admin.
// Two access levels only: super admin or regular user.
func GetIsSuperAdmin(c *fiber.Ctx) bool {
	if v := c.Locals(localIsSuperAdmin); v != nil { return v.(bool) }
	return false
}

// GenerateUUID returns a random 32-char hex string.
func GenerateUUID() string {
	b := make([]byte, 16)
	rand.Read(b) //nolint:errcheck
	return hex.EncodeToString(b)
}
