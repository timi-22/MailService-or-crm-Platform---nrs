// Package tracking is the infrastructure adapter for email open/click tracking.
// It serves two callers:
//
//   - the dispatch use-case, through the send feature's Tracker port, calls
//     InjectTracking to rewrite each recipient's HTML body (pure transform); and
//   - the public /track-email/{open,click} endpoints call RecordOpen / RecordClick
//     to flip the matching email_logs row when the pixel loads or the link is hit.
//
// The transform needs the app's public base URL (where the tracking endpoints
// live); the recording path needs the database. Both are held here so the
// business slice stays free of URLs and gorm.
package tracking

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"

	"email-service-app/business/send/_shared/contracts"
	pmodels "email-service-app/infrastructure/database/postgres/models"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

// Service holds the database handle, the app's public base URL, and a logger.
type Service struct {
	db     *gorm.DB
	appURL string
	logger *zap.Logger
}

// Compile-time proof the adapter satisfies the send feature's Tracker port.
var _ contracts.Tracker = (*Service)(nil)

// New builds the tracking service. A nil logger is tolerated via a no-op.
func New(db *gorm.DB, appURL string, logger *zap.Logger) *Service {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &Service{db: db, appURL: appURL, logger: logger}
}

// ─── Body injection ───────────────────────────────────────────────────────────

// InjectTracking modifies the outgoing HTML body to include:
//  1. An open-tracking pixel (1×1 img) just before </html>
//  2. Click-tracking wrappers around NRS website links (https://nrs.gov.ng)
//
// emailLogID is the primary key of the EmailLog row for this recipient. The
// function is a pure string transform — it never touches the database.
func (s *Service) InjectTracking(body, emailLogID string) string {
	if emailLogID == "" {
		return body
	}

	// ── 0. Ensure proper HTML wrapper ─────────────────────────────────────
	// The contenteditable editor often strips <html><body>. We need </html>
	// present for pixel injection, and a proper structure for email clients.
	hasHTML := strings.Contains(strings.ToLower(body), "</html>")
	if !hasHTML {
		body = `<!doctype html><html lang="en"><head><meta charset="utf-8"></head><body>` + body + `</body></html>`
	}

	// ── 1. Inject NRS web link if not already present ─────────────────────
	// Every outgoing email must contain the tracked NRS web link so click
	// tracking works. If the template doesn't have https://nrs.gov.ng, we
	// add it as a footer link just before the closing </body>.
	nrsURL := "https://nrs.gov.ng"
	trackClickBase := fmt.Sprintf("%s/track-email/click?id=%s&redirect=", s.appURL, url.QueryEscape(emailLogID))
	trackClick := trackClickBase + url.QueryEscape(nrsURL)

	if !strings.Contains(body, nrsURL) {
		nrsFooter := fmt.Sprintf(
			`<div style="text-align:center;padding:12px 0 4px;font-family:Arial,Helvetica,sans-serif;font-size:11px;color:#9ca3af;">`+
				`<a href="%s" style="color:#b91c1c;font-weight:600;text-decoration:underline;" target="_blank">NRS web</a>`+
				`</div>`,
			trackClick,
		)
		if idx := strings.Index(strings.ToLower(body), "</body>"); idx != -1 {
			body = body[:idx] + nrsFooter + body[idx:]
		} else {
			body = body + nrsFooter
		}
	} else {
		// Replace existing <a href="https://nrs.gov.ng..."> links
		body = injectClickIntoAnchors(body, emailLogID, trackClickBase)
		// Replace bare occurrences of https://nrs.gov.ng
		body = replaceBareURL(body, nrsURL, trackClick, emailLogID)
	}

	// ── 2. Inject open pixel just before </html> ─────────────────────────
	pixel := fmt.Sprintf(
		`<img src="%s/track-email/open?email-id=%s" width="1" height="1" alt="" style="display:none;border:0;width:1px;height:1px;" />`,
		s.appURL,
		url.QueryEscape(emailLogID),
	)

	if idx := strings.Index(strings.ToLower(body), "</html>"); idx != -1 {
		body = body[:idx] + pixel + body[idx:]
	} else {
		body = body + "\n" + pixel
	}

	return body
}

// injectClickIntoAnchors rewrites href attributes pointing to nrs.gov.ng to go
// through the click tracker instead.
func injectClickIntoAnchors(body, emailLogID, trackClickBase string) string {
	lower := strings.ToLower(body)
	result := body
	offset := 0

	for {
		idx := strings.Index(strings.ToLower(result[offset:]), `href="https://nrs.gov.ng`)
		if idx == -1 {
			break
		}
		abs := offset + idx + len(`href="`)
		// find the closing "
		end := strings.Index(result[abs:], `"`)
		if end == -1 {
			break
		}
		origURL := result[abs : abs+end]
		trackURL := trackClickBase + url.QueryEscape(origURL)
		result = result[:abs] + trackURL + result[abs+end:]
		offset = abs + len(trackURL) + 1
		_ = lower // avoid unused warning
	}
	return result
}

// replaceBareURL replaces bare https://nrs.gov.ng text (not inside href) with a
// styled tracked anchor: <a href="...tracker..." style="color:#b91c1c;...">NRS web</a>
func replaceBareURL(body, nrsURL, trackClick, _ string) string {
	// Only replace occurrences that are NOT already inside href=""
	// Simple heuristic: replace bare URL occurrences preceded by a space, >,
	// or start of string — not by href="
	parts := strings.Split(body, nrsURL)
	if len(parts) <= 1 {
		return body
	}

	var out strings.Builder
	for i, part := range parts {
		out.WriteString(part)
		if i < len(parts)-1 {
			// Check if the URL is already wrapped in href=""
			if strings.HasSuffix(strings.TrimRight(part, " \t"), `href="`) {
				// Already a link — leave as is (handled by injectClickIntoAnchors)
				out.WriteString(nrsURL)
			} else {
				// Bare occurrence — replace with styled tracked anchor
				out.WriteString(fmt.Sprintf(
					`<a href="%s" style="color:#b91c1c;font-weight:600;text-decoration:underline;" target="_blank">NRS web</a>`,
					trackClick,
				))
			}
		}
	}
	return out.String()
}

// ─── Database recording ───────────────────────────────────────────────────────

// RecordOpen marks the EmailLog row as opened AND delivered: a loaded pixel is the
// only signal that the message actually reached an inbox, so the first open sets
// viewed/viewed_at, delivered/delivered_at, and advances the status to "delivered".
// Called by the GET /track-email/open handler. Best-effort. The guard skips rows that
// are already viewed (idempotent first-open) or already clicked (a stronger state we
// must not downgrade).
func (s *Service) RecordOpen(ctx context.Context, emailLogID string) {
	now := time.Now()
	if err := s.db.WithContext(ctx).
		Model(&pmodels.EmailLog{}).
		Where("id = ? AND viewed = false AND status <> 'clicked'", emailLogID).
		Updates(map[string]interface{}{
			"viewed":       true,
			"viewed_at":    &now,
			"delivered":    true,
			"delivered_at": &now,
			"status":       "delivered",
		}).Error; err != nil {
		s.logger.Warn("tracking: failed to record open",
			zap.String("email_log_id", emailLogID),
			zap.Error(err),
		)
	}
}

// RecordClick marks the EmailLog row as clicked (clicked=true, clicked_at=now) and,
// because a click also proves the message was delivered, sets delivered=true while
// preserving any earlier open's delivered_at via COALESCE. Called by the GET
// /track-email/click handler before redirecting. Best-effort.
func (s *Service) RecordClick(ctx context.Context, emailLogID string) {
	now := time.Now()
	if err := s.db.WithContext(ctx).
		Model(&pmodels.EmailLog{}).
		Where("id = ?", emailLogID).
		Updates(map[string]interface{}{
			"clicked":      true,
			"clicked_at":   &now,
			"delivered":    true,
			"delivered_at": gorm.Expr("COALESCE(delivered_at, ?)", now),
			"status":       "clicked",
		}).Error; err != nil {
		s.logger.Warn("tracking: failed to record click",
			zap.String("email_log_id", emailLogID),
			zap.Error(err),
		)
	}
}
