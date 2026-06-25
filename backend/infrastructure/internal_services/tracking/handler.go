package tracking

import (
	"context"
	"encoding/base64"
	"net/url"
	"strings"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

// transparentGIF is a 1×1 transparent GIF pixel, decoded once at startup. Email
// clients fetch it when they render the message, which is what records the open.
var transparentGIF, _ = base64.StdEncoding.DecodeString(
	"R0lGODlhAQABAIAAAAAAAP///yH5BAEAAAAALAAAAAABAAEAAAIBRAA7",
)

// OpenHandler adapts GET /track-email/open?email-id=<id>: it records the open
// asynchronously (background context — the fiber ctx is recycled the moment the
// handler returns, so using it in the goroutine would race) then serves a
// no-store 1×1 GIF. No auth — the recipient's mail client calls this.
func OpenHandler(s *Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		emailLogID := strings.TrimSpace(c.Query("email-id"))
		if emailLogID != "" {
			go s.RecordOpen(context.Background(), emailLogID)
		}

		c.Set("Content-Type", "image/gif")
		c.Set("Cache-Control", "no-store, no-cache, must-revalidate, max-age=0")
		c.Set("Pragma", "no-cache")
		c.Set("Expires", "0")
		return c.Status(fiber.StatusOK).Send(transparentGIF)
	}
}

// ClickHandler adapts GET /track-email/click?id=<id>&redirect=<url>: it records
// the click asynchronously, then 302-redirects to the destination — but only when
// that destination is nrs.gov.ng or a subdomain, otherwise it falls back to the
// NRS homepage (open-redirect guard). No auth.
func ClickHandler(s *Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		emailLogID := strings.TrimSpace(c.Query("id"))
		redirectURL := strings.TrimSpace(c.Query("redirect"))

		if emailLogID != "" {
			go s.RecordClick(context.Background(), emailLogID)
		}

		if !isSafeRedirect(redirectURL) {
			s.logger.Warn("tracking: blocked unsafe redirect",
				zap.String("redirect", redirectURL),
				zap.String("email_log_id", emailLogID),
			)
			return c.Redirect("https://nrs.gov.ng", fiber.StatusFound)
		}

		return c.Redirect(redirectURL, fiber.StatusFound)
	}
}

// isSafeRedirect returns true only for URLs whose host is nrs.gov.ng or a subdomain.
func isSafeRedirect(raw string) bool {
	if raw == "" {
		return false
	}
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	host := strings.ToLower(u.Host)
	return host == "nrs.gov.ng" || strings.HasSuffix(host, ".nrs.gov.ng")
}
