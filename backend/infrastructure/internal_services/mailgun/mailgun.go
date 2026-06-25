// Package mailgun is the org-level HTTP email gateway — an alternative email
// Provider to per-user SMTP. It POSTs to Mailgun's /messages endpoint (basic-auth
// "api:<key>") and maps the HTTP response onto the SAME smtp.SendResult vocabulary
// the worker already persists, so the email pipeline branches on Provider without a
// new result type or a new retry path: a 429/5xx becomes a retryable "deferred",
// auth failures become "rejected", other 4xx become "bounced_hard".
package mailgun

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
	"time"

	"email-service-app/infrastructure/config"
	"email-service-app/infrastructure/internal_services/smtp"

	"go.uber.org/zap"
)

// Service is the Mailgun adapter. It holds no mutable state beyond the shared
// http.Client, so it is safe across the worker's goroutine pool.
type Service struct {
	cfg    config.MailgunConfig
	client *http.Client
	logger *zap.Logger
}

// New builds the Mailgun service. A nil logger is tolerated via a no-op.
func New(cfg config.MailgunConfig, logger *zap.Logger) *Service {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &Service{
		cfg:    cfg,
		client: &http.Client{Timeout: 30 * time.Second},
		logger: logger,
	}
}

// Configured reports whether a usable Mailgun config is present. The worker checks
// this before routing an email job to Mailgun, falling back to a clean failure
// rather than dialling an unconfigured gateway.
func (s *Service) Configured() bool {
	return s.cfg.APIKey != "" && s.cfg.Domain != ""
}

// Attachment is a file ready to be attached, bytes already fetched from the object
// store by the worker (mirrors smtp.Attachment).
type Attachment struct {
	FileName string
	Data     []byte
}

// Request carries one email for the Mailgun gateway. The worker populates it from
// the queue's EmailJob, exactly as it does the smtp.SendRequest.
type Request struct {
	FromEmail   string
	FromName    string
	ReplyTo     string
	ToEmail     string
	ToName      string
	Subject     string
	HTMLBody    string
	Attachments []Attachment
}

// Send delivers one email via Mailgun and returns an smtp.SendResult so the
// worker's existing record/retry logic applies unchanged. The body is multipart
// form-data so attachments ride alongside the text fields uniformly.
func (s *Service) Send(ctx context.Context, req Request) smtp.SendResult {
	if !s.Configured() {
		return smtp.SendResult{Status: "failed", ErrorText: "mailgun is not configured"}
	}
	if req.ToEmail == "" {
		return smtp.SendResult{Status: "failed", ErrorText: "to email is required"}
	}

	endpoint := fmt.Sprintf("%s/%s/messages", strings.TrimRight(s.cfg.APIBase, "/"), s.cfg.Domain)

	from := req.FromEmail
	if from == "" {
		from = s.cfg.FromAddr
	}
	fromName := req.FromName
	if fromName == "" {
		fromName = s.cfg.FromName
	}
	if fromName != "" {
		from = fmt.Sprintf("%s <%s>", fromName, from)
	}
	to := req.ToEmail
	if req.ToName != "" {
		to = fmt.Sprintf("%s <%s>", req.ToName, req.ToEmail)
	}

	var reqBody bytes.Buffer
	mw := multipart.NewWriter(&reqBody)
	_ = mw.WriteField("from", from)
	_ = mw.WriteField("to", to)
	_ = mw.WriteField("subject", req.Subject)
	_ = mw.WriteField("html", req.HTMLBody)
	if req.ReplyTo != "" && !strings.EqualFold(req.ReplyTo, req.FromEmail) {
		_ = mw.WriteField("h:Reply-To", req.ReplyTo)
	}
	for _, att := range req.Attachments {
		part, err := mw.CreateFormFile("attachment", att.FileName)
		if err != nil {
			return smtp.SendResult{Status: "failed", ErrorText: err.Error()}
		}
		if _, err := part.Write(att.Data); err != nil {
			return smtp.SendResult{Status: "failed", ErrorText: err.Error()}
		}
	}
	if err := mw.Close(); err != nil {
		return smtp.SendResult{Status: "failed", ErrorText: err.Error()}
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, &reqBody)
	if err != nil {
		return smtp.SendResult{Status: "failed", ErrorText: err.Error()}
	}
	httpReq.SetBasicAuth("api", s.cfg.APIKey)
	httpReq.Header.Set("Content-Type", mw.FormDataContentType())

	resp, err := s.client.Do(httpReq)
	if err != nil {
		// Transient transport fault → deferred so the worker schedules a retry.
		s.logger.Warn("mailgun: request failed", zap.String("to", req.ToEmail), zap.Error(err))
		return smtp.SendResult{Status: "deferred", SMTPCode: 421, ErrorText: sanitise(err.Error())}
	}
	defer resp.Body.Close() //nolint:errcheck
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))

	switch {
	case resp.StatusCode >= 200 && resp.StatusCode < 300:
		s.logger.Info("mailgun: message accepted", zap.String("to", req.ToEmail))
		return smtp.SendResult{Status: "sent", SMTPCode: 250}
	case resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500:
		// Rate-limited or gateway error → retryable.
		return smtp.SendResult{Status: "deferred", SMTPCode: 421, ErrorText: fmt.Sprintf("mailgun http %d: %s", resp.StatusCode, sanitise(string(body)))}
	case resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden:
		return smtp.SendResult{Status: "rejected", SMTPCode: 554, ErrorText: fmt.Sprintf("mailgun auth failed (http %d)", resp.StatusCode)}
	default:
		return smtp.SendResult{Status: "bounced_hard", SMTPCode: 550, ErrorText: fmt.Sprintf("mailgun http %d: %s", resp.StatusCode, sanitise(string(body)))}
	}
}

// sanitise trims overly long gateway error strings before they are persisted.
func sanitise(msg string) string {
	msg = strings.TrimSpace(msg)
	if len(msg) > 500 {
		msg = msg[:500] + " …(truncated)"
	}
	return msg
}
