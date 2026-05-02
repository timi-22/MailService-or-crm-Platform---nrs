// internal/services/smtp_cred/smtp_cred.go
//
// SmtpCredService orchestrates SMTP credential management:
//
//   TestAndAdd — test the connection first, then persist if successful
//   Update     — optionally re-test if server/port/password changed, then save
//   List       — return all credentials for the current user (no secrets)
//   GetByID    — return one credential for the current user (no secrets)
//   Delete     — remove a credential (cannot delete if it's the only one)
//
// The SMTP password is stored as-is in the database. If you want encryption
// at rest, add AES-GCM wrapping here before Create/Update and unwrapping
// in FindBySenderID — the worker and this service are the only places
// that ever read the plaintext password.
package smtp_cred_service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	smtp_cred_repo "email-service-app/internal/repositories/smtp_cred"
	smtp_service   "email-service-app/internal/services/smtp"
	"email-service-app/models"

	"go.uber.org/zap"
)

// Service orchestrates credential management.
type Service struct {
	repo     *smtp_cred_repo.Repository
	smtpSvc  *smtp_service.Service
	logger   *zap.Logger
}

func New(
	repo *smtp_cred_repo.Repository,
	smtpSvc *smtp_service.Service,
	logger *zap.Logger,
) *Service {
	return &Service{repo: repo, smtpSvc: smtpSvc, logger: logger}
}

// ─── Request types ────────────────────────────────────────────────────────────

// AddRequest is the body for POST /dashboard/email-addresses/test-and-add
type AddRequest struct {
	SenderName string `json:"sender_name"`
	Address    string `json:"address"`           // the from-email address
	ReplyTo    string `json:"reply_to"`
	MailServer string `json:"mail_server"`
	Port       int    `json:"submission_port"`   // frontend sends submission_port
	TLSMode    string `json:"tls_mode"`          // STARTTLS | SSL | NONE
	Username   string `json:"username"`          // often same as Address
	Password   string `json:"smtp_password"`
	IsDefault  bool   `json:"is_default"`
}

// UpdateRequest is the body for PUT /dashboard/email-addresses/:id
// Password is optional — empty string means keep existing.
type UpdateRequest struct {
	SenderName string `json:"sender_name"`
	Address    string `json:"address"`
	ReplyTo    string `json:"reply_to"`
	MailServer string `json:"mail_server"`
	Port       int    `json:"submission_port"`   // frontend sends submission_port
	TLSMode    string `json:"tls_mode"`
	Username   string `json:"username"`
	Password   string `json:"smtp_password"`     // blank = keep existing
	IsDefault  bool   `json:"is_default"`
}

// TestResult is returned by TestAndAdd and Update when re-testing.
type TestResult struct {
	Message         string `json:"test_result"`
	PasswordChanged bool   `json:"password_changed,omitempty"`
}

// ─── Public methods ───────────────────────────────────────────────────────────

// TestAndAdd tests the SMTP connection, then persists the credential.
// Returns the saved credential (secrets stripped by json:"-") plus the
// test result message.
func (s *Service) TestAndAdd(ctx context.Context, userID string, req *AddRequest) (*models.SmtpCredential, TestResult, error) {
	if err := s.validateAdd(req); err != nil {
		return nil, TestResult{}, err
	}

	// Normalise
	req.Address    = strings.TrimSpace(strings.ToLower(req.Address))
	req.TLSMode    = normaliseTLSMode(req.TLSMode)
	req.MailServer = strings.TrimSpace(req.MailServer)
	if req.Port == 0 {
		req.Port = defaultPort(req.TLSMode)
	}
	if req.Username == "" {
		req.Username = req.Address // username defaults to the from-address
	}

	// ── Test connection first ──────────────────────────────────────────────
	testMsg, err := s.smtpSvc.Test(&smtp_service.TestRequest{
		Server:    req.MailServer,
		Port:      req.Port,
		Username:  req.Username,
		Password:  req.Password,
		TLSMode:   req.TLSMode,
		FromEmail: req.Address,
	})
	if err != nil {
		return nil, TestResult{}, fmt.Errorf("SMTP test failed: %w", err)
	}

	s.logger.Info("smtp_cred: test passed — persisting",
		zap.String("address", req.Address),
		zap.String("server",  req.MailServer),
		zap.Int("port",       req.Port),
	)

	// ── If setting as default, clear existing defaults for this user ───────
	if req.IsDefault {
		s.clearDefaults(ctx, userID)
	}

	cred := &models.SmtpCredential{
		UserID:     userID,
		SenderName: strings.TrimSpace(req.SenderName),
		Address:    req.Address,
		ReplyTo:    strings.TrimSpace(req.ReplyTo),
		MailServer: req.MailServer,
		Port:       req.Port,
		TLSMode:    req.TLSMode,
		Username:   req.Username,
		Password:   req.Password,
		IsDefault:  req.IsDefault,
	}

	if err := s.repo.Create(ctx, cred); err != nil {
		if strings.Contains(err.Error(), "unique") || strings.Contains(err.Error(), "duplicate") {
			return nil, TestResult{}, errors.New("an address with that email already exists")
		}
		return nil, TestResult{}, fmt.Errorf("failed to save credential: %w", err)
	}

	return cred, TestResult{Message: testMsg}, nil
}

// Update saves changes to an existing credential.
// If server, port, TLSMode, or password changed it re-tests the connection first.
// Password: blank input = keep the existing stored password.
func (s *Service) Update(ctx context.Context, userID, credID string, req *UpdateRequest) (*models.SmtpCredential, TestResult, error) {
	cred, err := s.repo.FindByID(ctx, credID)
	if err != nil {
		return nil, TestResult{}, errors.New("credential not found")
	}
	if cred.UserID != userID {
		return nil, TestResult{}, errors.New("not authorised to edit this credential")
	}

	// Normalise inputs
	req.TLSMode = normaliseTLSMode(req.TLSMode)
	if req.Port == 0 {
		req.Port = defaultPort(req.TLSMode)
	}

	// Determine if re-test is needed
	passwordChanged  := req.Password != ""
	serverChanged    := req.MailServer != "" && req.MailServer != cred.MailServer
	portChanged      := req.Port != 0 && req.Port != cred.Port
	tlsChanged       := req.TLSMode != "" && req.TLSMode != cred.TLSMode

	needsRetest := passwordChanged || serverChanged || portChanged || tlsChanged

	// Resolve the password to use
	effectivePassword := cred.Password
	if passwordChanged {
		effectivePassword = req.Password
	}
	effectiveServer := cred.MailServer
	if req.MailServer != "" {
		effectiveServer = req.MailServer
	}
	effectivePort := cred.Port
	if req.Port != 0 {
		effectivePort = req.Port
	}
	effectiveTLS := cred.TLSMode
	if req.TLSMode != "" {
		effectiveTLS = req.TLSMode
	}
	effectiveUsername := cred.Username
	if req.Username != "" {
		effectiveUsername = req.Username
	}

	var testMsg string
	if needsRetest {
		testMsg, err = s.smtpSvc.Test(&smtp_service.TestRequest{
			Server:    effectiveServer,
			Port:      effectivePort,
			Username:  effectiveUsername,
			Password:  effectivePassword,
			TLSMode:   effectiveTLS,
			FromEmail: cred.Address,
		})
		if err != nil {
			return nil, TestResult{}, fmt.Errorf("SMTP test failed: %w", err)
		}
	}

	// Apply updates
	if req.SenderName != "" { cred.SenderName = strings.TrimSpace(req.SenderName) }
	if req.Address    != "" { cred.Address    = strings.TrimSpace(strings.ToLower(req.Address)) }
	if req.ReplyTo    != "" { cred.ReplyTo    = strings.TrimSpace(req.ReplyTo) }
	cred.MailServer = effectiveServer
	cred.Port       = effectivePort
	cred.TLSMode    = effectiveTLS
	cred.Username   = effectiveUsername
	cred.Password   = effectivePassword
	cred.IsDefault  = req.IsDefault

	if req.IsDefault {
		s.clearDefaults(ctx, userID)
	}

	if err := s.repo.Update(ctx, cred); err != nil {
		return nil, TestResult{}, fmt.Errorf("failed to save changes: %w", err)
	}

	return cred, TestResult{Message: testMsg, PasswordChanged: passwordChanged}, nil
}

// GetByID returns one credential belonging to the current user.
func (s *Service) GetByID(ctx context.Context, userID, credID string) (*models.SmtpCredential, error) {
	cred, err := s.repo.FindByID(ctx, credID)
	if err != nil {
		return nil, errors.New("credential not found")
	}
	if cred.UserID != userID {
		return nil, errors.New("not authorised")
	}
	return cred, nil
}

// List returns all credentials for the user.
func (s *Service) List(ctx context.Context) ([]models.SmtpCredential, error) {
	return s.repo.List(ctx)
}

// ─── Helpers ──────────────────────────────────────────────────────────────────

func (s *Service) validateAdd(req *AddRequest) error {
	switch {
	case strings.TrimSpace(req.SenderName) == "":
		return errors.New("sender_name is required")
	case strings.TrimSpace(req.Address) == "":
		return errors.New("address (from-email) is required")
	case strings.TrimSpace(req.MailServer) == "":
		return errors.New("mail_server is required")
	case req.Password == "":
		return errors.New("smtp_password is required")
	}
	return nil
}

// clearDefaults sets is_default=false on all credentials for this user.
// Called before marking a new one as default.
func (s *Service) clearDefaults(ctx context.Context, userID string) {
	// Best-effort — if it fails, the user just ends up with two defaults,
	// which is harmless (list is ordered is_default DESC).
	_ = s.repo.ClearDefaults(ctx, userID)
}

func normaliseTLSMode(mode string) string {
	switch strings.ToUpper(strings.TrimSpace(mode)) {
	case "SSL":
		return models.SmtpTLSSSL
	case "NONE":
		return models.SmtpTLSNone
	default:
		return models.SmtpTLSStartTLS
	}
}

func defaultPort(tlsMode string) int {
	switch tlsMode {
	case models.SmtpTLSSSL:
		return 465
	case models.SmtpTLSNone:
		return 25
	default:
		return 587
	}
}
