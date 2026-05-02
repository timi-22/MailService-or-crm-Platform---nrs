// internal/controllers/tracking/tracking.go
//
// HTTP handlers for email open and click tracking.
//
// GET /track-email/open?email-id=<id>
//
//	Records an open event and returns a 1×1 transparent GIF.
//	Email clients load this pixel when they render the email.
//
// GET /track-email/click?id=<id>&redirect=<url>
//
//	Records a click event and issues a 302 redirect to the original URL.
//	Used when recipients click the NRS web link in the email.
package tracking_controller

import (
	"context"
	"encoding/base64"
	"net/url"
	"strings"

	tracking_service "email-service-app/internal/services/tracking"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

// transparentGIF is a 1×1 transparent GIF pixel, base64-encoded.
var transparentGIF, _ = base64.StdEncoding.DecodeString(
	"R0lGODlhAQABAIAAAAAAAP///yH5BAEAAAAALAAAAAABAAEAAAIBRAA7",
)

type Controller struct {
	logger  *zap.Logger
	service *tracking_service.Service
}

func New(logger *zap.Logger, svc *tracking_service.Service) *Controller {
	return &Controller{logger: logger, service: svc}
}

// Open — GET /track-email/open?email-id=<emailLogID>
//
// Records the open event asynchronously then returns a 1×1 transparent GIF.
// No auth required — called by the recipient's email client.
//
// IMPORTANT: we use context.Background() in the goroutine, NOT c.Context().
// Fiber's c.Context() is a pooled fasthttp.RequestCtx — it gets recycled the
// moment this handler returns. Using it in a goroutine causes data races.
func (ctrl *Controller) Open(c *fiber.Ctx) error {
	emailLogID := strings.TrimSpace(c.Query("email-id"))
	if emailLogID != "" {
		go ctrl.service.RecordOpen(context.Background(), emailLogID)
	}

	c.Set("Content-Type", "image/gif")
	c.Set("Cache-Control", "no-store, no-cache, must-revalidate, max-age=0")
	c.Set("Pragma", "no-cache")
	c.Set("Expires", "0")
	return c.Status(fiber.StatusOK).Send(transparentGIF)
}

// Click — GET /track-email/click?id=<emailLogID>&redirect=<url>
//
// Records the click event asynchronously, validates the redirect URL,
// then issues a 302 redirect to the original destination.
// No auth required — called when a recipient clicks the NRS web link.
func (ctrl *Controller) Click(c *fiber.Ctx) error {
	emailLogID := strings.TrimSpace(c.Query("id"))
	redirectURL := strings.TrimSpace(c.Query("redirect"))

	if emailLogID != "" {
		go ctrl.service.RecordClick(context.Background(), emailLogID)
	}

	// Validate redirect URL to prevent open-redirect attacks.
	// Only allow nrs.gov.ng and subdomains.
	if !isSafeRedirect(redirectURL) {
		ctrl.logger.Warn("tracking: blocked unsafe redirect",
			zap.String("redirect", redirectURL),
			zap.String("email_log_id", emailLogID),
		)
		return c.Redirect("https://nrs.gov.ng", fiber.StatusFound)
	}

	return c.Redirect(redirectURL, fiber.StatusFound)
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
