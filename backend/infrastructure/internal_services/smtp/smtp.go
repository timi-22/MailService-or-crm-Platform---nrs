// Package smtp is the infrastructure adapter that talks to external mail
// servers. It is the only layer that opens SMTP connections.
//
// Right now it exposes the connection PROBE used by the smtpcredential feature's
// test-and-add / update flows: Test dials the server, authenticates, and closes
// without sending a message. The message-sending path (Send) used by the email
// worker is added when that runtime lands, reusing buildClient below.
//
// TLS modes (stored in smtp_credentials.tls_mode):
//
//	STARTTLS — port 587, upgrade after EHLO  (default, recommended)
//	SSL      — port 465, implicit TLS from the start
//	NONE     — port 25, plaintext (internal relay only)
package smtp

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"

	"email-service-app/business/smtpcredential/_shared/contracts"

	mail "github.com/wneessen/go-mail"
	"go.uber.org/zap"
)

// Service wraps the logger and holds no mutable state — safe across goroutines.
type Service struct {
	logger *zap.Logger
}

// Compile-time proof the adapter satisfies the smtpcredential Tester port.
var _ contracts.Tester = (*Service)(nil)

// New builds the SMTP service. A nil logger is tolerated via a no-op.
func New(logger *zap.Logger) *Service {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &Service{logger: logger}
}

// Test verifies the SMTP credentials work WITHOUT sending an email. It returns a
// human-readable description of the connection on success, or a diagnostic error
// on failure. The dial honours the caller's context, capped at 30s.
func (s *Service) Test(ctx context.Context, server string, port int, username, password, tlsMode string) (string, error) {
	if server == "" {
		return "", errors.New("server address is required")
	}
	if port == 0 {
		port = defaultPort(tlsMode)
	}

	client, err := s.buildClient(server, port, username, password, tlsMode)
	if err != nil {
		return "", fmt.Errorf("failed to create SMTP client: %w", err)
	}

	// Connect → authenticate → close, without sending a message.
	dialCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	if err := client.DialWithContext(dialCtx); err != nil {
		return "", diagnoseError(server, port, tlsMode, err)
	}
	_ = client.Close()

	msg := fmt.Sprintf(
		"Connection successful — server: %s:%d, TLS: %s, username: %s",
		server, port, tlsMode, username,
	)
	s.logger.Info("smtp: test connection succeeded",
		zap.String("server", server),
		zap.Int("port", port),
		zap.String("tls_mode", tlsMode),
		zap.String("username", username),
	)
	return msg, nil
}

// buildClient creates a configured go-mail client.
// Auth: SMTPAuthLogin works with all major providers (Gmail, Office365, SES, …).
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

// diagnoseError converts a connection-level error into a helpful message. It
// probes TCP reachability first so we can report "port not open" rather than a
// confusing TLS handshake error.
func diagnoseError(server string, port int, tlsMode string, err error) error {
	addr := net.JoinHostPort(server, strconv.Itoa(port))

	// Quick TCP probe (2s deadline).
	conn, tcpErr := net.DialTimeout("tcp", addr, 2*time.Second)
	if tcpErr != nil {
		return fmt.Errorf(
			"cannot reach %s — is the server address correct and port %d open? (TCP error: %v)",
			addr, port, tcpErr,
		)
	}
	conn.Close()

	// TCP is reachable — the error is TLS or AUTH related.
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
		return errors.New("authentication failed — check your username and password")
	case strings.Contains(errStr, "534") || strings.Contains(errStr, "application-specific"):
		return errors.New(
			"server requires an app-specific password (Gmail/Outlook with 2FA) — " +
				"generate one in your account security settings",
		)
	default:
		return fmt.Errorf("SMTP error from %s: %v", addr, err)
	}
}
