package auth

import (
	"strings"

	"email-service-app/infrastructure/internal_services/jwt_service"

	"github.com/gofiber/fiber/v2"
)

// PageTokenCookie is the cookie the frontend mirrors the access token into so the
// SERVER can identify the caller on a top-level page navigation. The Authorization
// header that gates API calls is set by fetch() and never rides along when a browser
// loads an HTML page, so admin PAGE routes can only be gated via a cookie. The name
// matches the localStorage key (ms_access_token) the frontend already uses; the value
// is the same JWT, so this exposes no new secret (it already lives in JS-readable
// localStorage).
const PageTokenCookie = "ms_access_token"

// RequireSuperAdminPage gates a server-rendered admin PAGE route — it stops a
// non-admin (or a signed-out visitor) from loading an admin page's HTML by typing
// its URL, which the Bearer API guard alone can't do because navigations carry no
// Authorization header.
//
// It reads the access token from the PageTokenCookie and validates the SIGNATURE
// while tolerating expiry (VerifyAccessTokenAllowExpired): a signed token proves the
// is_superadmin claim is one WE issued, which is all a routing decision needs. The
// real expiry window and session/blacklist/deleted checks stay enforced by the
// Bearer auth middleware on every data API the page subsequently calls — this guard
// is UX/defence-in-depth for the page shell, not the authority on data access.
//
//	missing / bad-signature cookie → 302 /login  (you're not signed in)
//	valid signature, not admin     → 302 /        (signed in, but admin-only page)
//	valid signature + admin         → c.Next()     (serve the page)
func RequireSuperAdminPage(jwtSvc *jwt_service.Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		tok := strings.TrimSpace(c.Cookies(PageTokenCookie))
		if tok == "" {
			return c.Redirect("/login", fiber.StatusFound)
		}
		cl, err := jwtSvc.VerifyAccessTokenAllowExpired(tok)
		if err != nil {
			return c.Redirect("/login", fiber.StatusFound)
		}
		if !cl.IsSuperAdmin {
			return c.Redirect("/", fiber.StatusFound)
		}
		return c.Next()
	}
}
