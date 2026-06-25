package http

import (
	"fmt"
	"net/url"

	"email-service-app/business/identity/ssoinitiate"

	"github.com/gofiber/fiber/v2"
)

// Handler adapts GET /api/v1/auth/sso/initiate onto the use-case. On any error
// it redirects to /login?error=sso_init_failed, exactly as the original
// controller did.
func Handler(uc ssoinitiate.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		out, err := uc.Execute(c.UserContext())
		if err != nil {
			return c.Redirect(fmt.Sprintf("/login?error=%s", url.QueryEscape("sso_init_failed")), fiber.StatusFound)
		}
		return c.Redirect(out.RedirectURL, fiber.StatusFound)
	}
}
