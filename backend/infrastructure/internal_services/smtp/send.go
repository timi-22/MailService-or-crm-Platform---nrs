// This file adds the message-SENDING half of the SMTP adapter, used by the email
// worker runtime. The probe half (Test) lives in smtp.go; both share buildClient /
// defaultPort / diagnoseError defined there. Keeping send here means smtp.go stays
// focused on the credential-test flow while this file carries the worker's needs:
// build a go-mail message from a job, dial-and-send, and translate the server's
// response (or a transport failure) into a stable SendResult the worker persists.
package smtp

import (
	"bytes"
	"errors"
	"fmt"
	"strconv"
	"strings"

	mail "github.com/wneessen/go-mail"
	"go.uber.org/zap"
)

// SendRequest carries everything needed to send one email. The worker populates it
// from the queue's EmailJob (the SMTP fields are a snapshot of the sender's
// credential taken at dispatch time, so the worker stays stateless).
type SendRequest struct {
	// Envelope
	FromEmail string
	FromName  string
	ReplyTo   string
	ToEmail   string
	ToName    string
	Subject   string
	HTMLBody  string

	// SMTP server (serialised at dispatch time)
	Server   string // e.g. "smtp.office365.com"
	Port     int    // 587 (STARTTLS) | 465 (SSL) | 25 (NONE)
	Username string
	Password string
	TLSMode  string // "STARTTLS" | "SSL" | "NONE"

	// Attachments already fetched from the object store.
	Attachments []Attachment
}

// Attachment is a file ready to be attached, bytes already in memory.
type Attachment struct {
	FileName    string
	ContentType string
	Data        []byte
}

// SendResult carries the outcome of one send attempt. Status is one of
// "sent" | "deferred" | "bounced_hard" | "bounced_soft" | "rejected" | "failed".
type SendResult struct {
	Status    string
	SMTPCode  int
	ErrorText string
}

// ErrNoSMTPServer signals a blank server — the worker falls back to MockSend.
var ErrNoSMTPServer = errors.New("no smtp server configured — using mock")

// Send delivers one email. It always returns a SendResult and never panics: the
// worker is responsible for the DB updates and SSE events that follow.
func (s *Service) Send(req *SendRequest) SendResult {
	if err := validateSendRequest(req); err != nil {
		return SendResult{Status: "failed", SMTPCode: 0, ErrorText: err.Error()}
	}

	result, err := s.doSend(req)
	if err != nil {
		code := extractSMTPCode(err)
		if code == 0 {
			// Connection / network / TLS error — transient, retry later.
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

// MockSend returns a deterministic fake result for dev/test when no SMTP server is
// configured. The 25-element pool matches the legacy mock exactly, so the demo
// dashboard shows the same spread of sent/deferred/bounced outcomes.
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

// MapSMTPCode converts a numeric SMTP response code into a status string.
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

// doSend builds the message, dials, and sends. It reuses buildClient from smtp.go.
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

	// Reply-To (only when it differs from From).
	if req.ReplyTo != "" && !strings.EqualFold(req.ReplyTo, req.FromEmail) {
		if err := msg.ReplyTo(req.ReplyTo); err != nil {
			return nil, fmt.Errorf("set reply-to: %w", err)
		}
	}

	msg.Subject(req.Subject)
	msg.SetBodyString(mail.TypeTextHTML, req.HTMLBody)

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

// validateSendRequest catches obviously broken requests before dialling.
func validateSendRequest(req *SendRequest) error {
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

// extractSMTPCode parses the 3-digit SMTP response code from an error string.
// go-mail surfaces server responses as "smtp error: 550 5.1.1 …" or similar.
func extractSMTPCode(err error) int {
	if err == nil {
		return 250
	}
	msg := err.Error()
	for i := 0; i <= len(msg)-3; i++ {
		// Must be at the start OR preceded by a non-digit.
		if i > 0 && msg[i-1] >= '0' && msg[i-1] <= '9' {
			continue
		}
		// Must be at the end OR followed by a non-digit.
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

// sanitiseError trims overly long SMTP error strings before they are persisted.
func sanitiseError(msg string) string {
	if len(msg) > 500 {
		msg = msg[:500] + " …(truncated)"
	}
	return msg
}
