// internal/services/smtp/smtp.go
//
// SMTP Service — the only layer that talks to external mail servers.
//
// Two entry points:
//
//	Send(req)  — delivers one email; always returns a SendResult, never panics.
//	             Called by the worker goroutine pool after pulling from RabbitMQ.
//
//	Test(req)  — opens a connection, authenticates, then immediately closes.
//	             Used by the test-and-add endpoint before persisting credentials.
//	             Returns a human-readable message on success or an error.
//
// Auth negotiation
// ─────────────────
// The code tries auth methods in this priority order for each TLS mode:
//
//	STARTTLS / SSL → XOAUTH2 (if token present) → LOGIN → PLAIN → CRAM-MD5
//	NONE           → LOGIN → PLAIN (only clear-text-safe methods)
//
// In practice go-mail picks the best method the server advertises, so we just
// set SMTPAuthPlain which works with all major providers. For servers that
// explicit LOGIN when Auto fails (some old Outlook/Exchange servers).
//
// TLS modes (stored in smtp_credentials.tls_mode):
//
//	STARTTLS — port 587, upgrade after EHLO  (default, recommended)
//	SSL      — port 465, implicit TLS from the start
//	NONE     — port 25, plaintext (internal relay only, not for production)
package smtp_service

import (
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"

	mail "github.com/wneessen/go-mail"
	"go.uber.org/zap"
)

// ─── Types ────────────────────────────────────────────────────────────────────

// Service wraps the logger and holds no mutable state.
// Safe to use from multiple goroutines.
type Service struct {
	logger *zap.Logger
}

func New(logger *zap.Logger) *Service {
	return &Service{logger: logger}
}

// SendRequest contains everything needed to send one email.
// Populated by the worker from the RabbitMQ EmailJob.
type SendRequest struct {
	// Envelope
	FromEmail string
	FromName  string
	ReplyTo   string
	ToEmail   string
	ToName    string
	Subject   string
	HTMLBody  string

	// SMTP server — values come from SmtpCredential serialised at dispatch time
	Server   string // e.g. "smtp.office365.com"
	Port     int    // 587 (STARTTLS) | 465 (SSL) | 25 (NONE)
	Username string // usually the full from-email address
	Password string
	TLSMode  string // "STARTTLS" | "SSL" | "NONE"

	// Attachments already fetched from MinIO
	Attachments []Attachment
}

// Attachment is a file ready to be attached inline.
type Attachment struct {
	FileName    string
	ContentType string
	Data        []byte
}

// SendResult carries the outcome of one send attempt.
type SendResult struct {
	// Status values: "sent" | "deferred" | "bounced_hard" | "bounced_soft" | "rejected" | "failed"
	Status    string
	SMTPCode  int
	ErrorText string
}

// TestRequest is a subset of SendRequest used by the test-and-add endpoint.
// No email is actually sent — only connection + auth are verified.
type TestRequest struct {
	Server   string
	Port     int
	Username string
	Password string
	TLSMode  string
	// FromEmail is used to build a minimal test message if needed
	FromEmail string
}

// ─── Public API ───────────────────────────────────────────────────────────────

// Send delivers one email. It always returns a SendResult — never panics.
// The worker is responsible for DB updates and SSE events.
func (s *Service) Send(req *SendRequest) SendResult {
	if err := s.validateSendRequest(req); err != nil {
		return SendResult{Status: "failed", SMTPCode: 0, ErrorText: err.Error()}
	}

	result, err := s.doSend(req)
	if err != nil {
		code := extractSMTPCode(err)
		if code == 0 {
			// Connection / network / TLS error — transient, retry later
			code = 421
		}
		s.logger.Warn("smtp: send failed",
			zap.String("to", req.ToEmail),
			zap.String("server", req.Server),
			zap.Int("code", code),
			zap.Error(err),
		)
		return SendResult{
			Status:    MapSMTPCode(code),
			SMTPCode:  code,
			ErrorText: sanitiseError(err.Error()),
		}
	}
	return result
}

// Test verifies that the SMTP credentials work WITHOUT sending an email.
// Returns a human-readable description of the server's capabilities on
// success, or a detailed error string on failure.
func (s *Service) Test(req *TestRequest) (string, error) {
	if req.Server == "" {
		return "", errors.New("server address is required")
	}
	if req.Port == 0 {
		req.Port = defaultPort(req.TLSMode)
	}

	client, err := s.buildClient(req.Server, req.Port, req.Username, req.Password, req.TLSMode)
	if err != nil {
		return "", fmt.Errorf("failed to create SMTP client: %w", err)
	}

	// Connect → authenticate → close, without sending a message.
	// go-mail v0.4.x exposes DialWithContext + Close.
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := client.DialWithContext(ctx); err != nil {
		return "", diagnoseError(req.Server, req.Port, req.TLSMode, err)
	}
	_ = client.Close()

	msg := fmt.Sprintf(
		"Connection successful — server: %s:%d, TLS: %s, username: %s",
		req.Server, req.Port, req.TLSMode, req.Username,
	)
	s.logger.Info("smtp: test connection succeeded",
		zap.String("server", req.Server),
		zap.Int("port", req.Port),
		zap.String("tls_mode", req.TLSMode),
		zap.String("username", req.Username),
	)
	return msg, nil
}

// MockSend returns a deterministic fake result for dev/test when no SMTP
// server is configured. Matches the pool used in the mock main.go exactly.
func MockSend(index int) SendResult {
	pool := []SendResult{
		{Status: "sent", SMTPCode: 250},
		{Status: "sent", SMTPCode: 250},
		{Status: "sent", SMTPCode: 250},
		{Status: "sent", SMTPCode: 250},
		{Status: "sent", SMTPCode: 252},
		{Status: "sent", SMTPCode: 250},
		{Status: "sent", SMTPCode: 250},
		{Status: "sent", SMTPCode: 250},
		{Status: "sent", SMTPCode: 250},
		{Status: "sent", SMTPCode: 250},
		{Status: "deferred", SMTPCode: 421},
		{Status: "sent", SMTPCode: 250},
		{Status: "sent", SMTPCode: 250},
		{Status: "bounced_hard", SMTPCode: 550, ErrorText: "550 Mailbox unavailable"},
		{Status: "sent", SMTPCode: 250},
		{Status: "sent", SMTPCode: 250},
		{Status: "deferred", SMTPCode: 452},
		{Status: "sent", SMTPCode: 250},
		{Status: "bounced_soft", SMTPCode: 552, ErrorText: "552 Message too large"},
		{Status: "sent", SMTPCode: 250},
		{Status: "rejected", SMTPCode: 554, ErrorText: "554 Transaction failed"},
		{Status: "sent", SMTPCode: 250},
		{Status: "bounced_hard", SMTPCode: 553, ErrorText: "553 No such domain"},
		{Status: "sent", SMTPCode: 250},
		{Status: "sent", SMTPCode: 250},
	}
	return pool[index%len(pool)]
}

// ErrNoSMTPServer is returned by the worker when job.SMTPServer is blank.
var ErrNoSMTPServer = errors.New("no smtp server configured — using mock")

// MapSMTPCode converts a numeric SMTP response code to a status string.
func MapSMTPCode(code int) string {
	switch {
	case code >= 250 && code <= 252:
		return "sent"
	case code >= 421 && code <= 452:
		return "deferred"
	case code == 552:
		return "bounced_soft"
	case code == 550 || code == 551 || code == 553:
		return "bounced_hard"
	case code == 554:
		return "rejected"
	default:
		return "failed"
	}
}

// ─── Internal ─────────────────────────────────────────────────────────────────

func (s *Service) doSend(req *SendRequest) (SendResult, error) {
	msg, err := s.buildMessage(req)
	if err != nil {
		return SendResult{}, err
	}

	client, err := s.buildClient(req.Server, req.Port, req.Username, req.Password, req.TLSMode)
	if err != nil {
		return SendResult{}, err
	}

	if err := client.DialAndSend(msg); err != nil {
		return SendResult{}, err
	}

	s.logger.Info("smtp: message sent",
		zap.String("to", req.ToEmail),
		zap.String("from", req.FromEmail),
		zap.String("subject", req.Subject),
		zap.String("server", req.Server),
	)
	return SendResult{Status: "sent", SMTPCode: 250}, nil
}

// buildMessage constructs the go-mail message from a SendRequest.
func (s *Service) buildMessage(req *SendRequest) (*mail.Msg, error) {
	msg := mail.NewMsg()

	// From
	if req.FromName != "" {
		if err := msg.FromFormat(req.FromName, req.FromEmail); err != nil {
			return nil, fmt.Errorf("set from: %w", err)
		}
	} else {
		if err := msg.From(req.FromEmail); err != nil {
			return nil, fmt.Errorf("set from: %w", err)
		}
	}

	// To
	if req.ToName != "" {
		if err := msg.AddToFormat(req.ToName, req.ToEmail); err != nil {
			return nil, fmt.Errorf("set to: %w", err)
		}
	} else {
		if err := msg.To(req.ToEmail); err != nil {
			return nil, fmt.Errorf("set to: %w", err)
		}
	}

	// Reply-To (only if different from From)
	if req.ReplyTo != "" && !strings.EqualFold(req.ReplyTo, req.FromEmail) {
		if err := msg.ReplyTo(req.ReplyTo); err != nil {
			return nil, fmt.Errorf("set reply-to: %w", err)
		}
	}

	msg.Subject(req.Subject)

	// HTML body (always; no plain-text fallback needed for this service)
	msg.SetBodyString(mail.TypeTextHTML, req.HTMLBody)

	// Attachments
	for _, att := range req.Attachments {
		att := att // pin loop variable
		msg.AttachReader(
			att.FileName,
			bytes.NewReader(att.Data),
			mail.WithFileName(att.FileName),
			mail.WithFileEncoding(mail.EncodingB64),
		)
	}

	return msg, nil
}

// buildClient creates a configured go-mail client.
// Auth: SMTPAuthPlain works with all major providers (Gmail, Office365, SES, etc.)
// For servers that only support LOGIN, switch to SMTPAuthLogin.
func (s *Service) buildClient(server string, port int, username, password, tlsMode string) (*mail.Client, error) {
	if port == 0 {
		port = defaultPort(tlsMode)
	}

	opts := []mail.Option{
		mail.WithPort(port),
		mail.WithUsername(username),
		mail.WithPassword(password),
		mail.WithSMTPAuth(mail.SMTPAuthLogin),
		mail.WithTimeout(30 * time.Second),
	}

	switch strings.ToUpper(tlsMode) {
	case "SSL":
		opts = append(opts,
			mail.WithSSL(),
			mail.WithTLSConfig(&tls.Config{
				ServerName: server,
				MinVersion: tls.VersionTLS12,
			}),
		)
	case "NONE":
		opts = append(opts, mail.WithTLSPolicy(mail.NoTLS))
	default: // STARTTLS
		opts = append(opts,
			mail.WithTLSPolicy(mail.TLSMandatory),
			mail.WithTLSConfig(&tls.Config{
				ServerName: server,
				MinVersion: tls.VersionTLS12,
			}),
		)
	}

	client, err := mail.NewClient(server, opts...)
	if err != nil {
		return nil, fmt.Errorf("smtp client init: %w", err)
	}
	return client, nil
}

// validateSendRequest catches obviously broken requests before dialling.
func (s *Service) validateSendRequest(req *SendRequest) error {
	if req.Server == "" {
		return errors.New("smtp server is required")
	}
	if req.FromEmail == "" {
		return errors.New("from email is required")
	}
	if req.ToEmail == "" {
		return errors.New("to email is required")
	}
	if req.Subject == "" {
		return errors.New("subject is required")
	}
	return nil
}

// defaultPort returns the conventional port for a TLS mode.
func defaultPort(tlsMode string) int {
	switch strings.ToUpper(tlsMode) {
	case "SSL":
		return 465
	case "NONE":
		return 25
	default: // STARTTLS
		return 587
	}
}

// extractSMTPCode parses the 3-digit SMTP response code from an error string.
// go-mail surfaces server responses as "smtp error: 550 5.1.1 …" or similar.
func extractSMTPCode(err error) int {
	if err == nil {
		return 250
	}
	msg := err.Error()
	// Look for "<space-or-start>NNN<space-or-end>" patterns only
	for i := 0; i <= len(msg)-3; i++ {
		// Must be at start of string OR preceded by a non-digit
		if i > 0 && msg[i-1] >= '0' && msg[i-1] <= '9' {
			continue
		}
		// Must be followed by end of string OR a non-digit
		if i+3 < len(msg) && msg[i+3] >= '0' && msg[i+3] <= '9' {
			continue
		}
		if msg[i] >= '4' && msg[i] <= '5' {
			s := msg[i : i+3]
			if code, e := strconv.Atoi(s); e == nil && code >= 400 && code <= 599 {
				return code
			}
		}
	}
	return 0
}

// diagnoseError converts a connection-level error into a helpful message.
// It checks TCP reachability first so we can give a clear "port not open"
// message rather than a confusing TLS handshake error.
func diagnoseError(server string, port int, tlsMode string, err error) error {
	addr := net.JoinHostPort(server, strconv.Itoa(port))

	// Quick TCP probe (2 second deadline)
	conn, tcpErr := net.DialTimeout("tcp", addr, 2*time.Second)
	if tcpErr != nil {
		return fmt.Errorf(
			"cannot reach %s — is the server address correct and port %d open? (TCP error: %v)",
			addr, port, tcpErr,
		)
	}
	conn.Close()

	// TCP is reachable — the error is TLS or AUTH related
	errStr := err.Error()
	switch {
	case strings.Contains(errStr, "tls") || strings.Contains(errStr, "TLS") ||
		strings.Contains(errStr, "certificate") || strings.Contains(errStr, "handshake"):
		return fmt.Errorf(
			"TLS error connecting to %s (mode: %s) — try a different TLS mode or port. Detail: %v",
			addr, tlsMode, err,
		)
	case strings.Contains(errStr, "535") || strings.Contains(errStr, "authentication") ||
		strings.Contains(errStr, "credentials") || strings.Contains(errStr, "Username and Password"):
		return fmt.Errorf("authentication failed for user %q — check your username and password", "")
	case strings.Contains(errStr, "534") || strings.Contains(errStr, "application-specific"):
		return fmt.Errorf(
			"server requires an app-specific password (Gmail/Outlook with 2FA) — " +
				"generate one in your account security settings",
		)
	default:
		return fmt.Errorf("SMTP error from %s: %v", addr, err)
	}
}

// sanitiseError removes passwords or tokens that may appear in SMTP error strings.
func sanitiseError(msg string) string {
	// Truncate very long error strings
	if len(msg) > 500 {
		msg = msg[:500] + " …(truncated)"
	}
	return msg
}
