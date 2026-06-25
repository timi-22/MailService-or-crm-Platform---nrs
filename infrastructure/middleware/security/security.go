// Package security provides the HTTP security-header middleware applied to every
// response — the hardening headers (HSTS, frame / content-type / XSS protections,
// referrer + cross-domain + permissions policies) mirrored from the reference
// services. It is a pure header setter with no config or I/O.
//
// Content-Security-Policy is deliberately NOT set here: this runtime also serves
// the static frontend from the same origin (app.Static("/static", …)), and a
// strict CSP would break that UI's inline styles/scripts and external fonts. CSP
// belongs on the fronting nginx where the asset origins are known.
package security

import "github.com/gofiber/fiber/v2"

// New returns middleware that stamps the standard security headers on every
// response before handing off to the next handler.
func New() fiber.Handler {
	return func(c *fiber.Ctx) error {
		c.Set("X-XSS-Protection", "1; mode=block")
		c.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains; preload")
		c.Set("X-Frame-Options", "SAMEORIGIN")
		c.Set("X-Content-Type-Options", "nosniff")
		c.Set("X-Permitted-Cross-Domain-Policies", "none")
		c.Set("Referrer-Policy", "no-referrer")
		c.Set("Permissions-Policy", "microphone=(), camera=()")
		return c.Next()
	}
}
