// Package testandadd is the "test the SMTP connection, then persist" use-case
// behind POST /api/v1/dashboard/email-addresses/test-and-add. The server is
// contacted BEFORE anything is written: a failed probe persists nothing. The
// validate → normalise → test → (clear defaults) → create ordering is preserved
// verbatim from the legacy service.
package testandadd

import (
	"context"
	"fmt"
	"strings"

	"email-service-app/business/_cores/models"
	"email-service-app/business/smtpcredential/_shared/contracts"
)

type UseCase struct {
	Repo      contracts.Repo
	Tester    contracts.Tester
	Directory contracts.SenderDirectory
}

func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	// Validate the raw (trimmed) submission before touching anything.
	switch {
	case strings.TrimSpace(in.SenderName) == "":
		return Output{}, ErrSenderNameRequired
	case strings.TrimSpace(in.Address) == "":
		return Output{}, ErrAddressRequired
	case strings.TrimSpace(in.MailServer) == "":
		return Output{}, ErrMailServerRequired
	case in.Password == "":
		return Output{}, ErrPasswordRequired
	}

	// Normalise.
	address := strings.TrimSpace(strings.ToLower(in.Address))
	tlsMode := models.NormaliseTLSMode(in.TLSMode)
	server := strings.TrimSpace(in.MailServer)
	port := in.Port
	if port == 0 {
		port = models.DefaultPort(tlsMode)
	}
	username := in.Username
	if username == "" {
		username = address // username defaults to the from-address
	}

	// Test the connection first — nothing is persisted if this fails.
	testMsg, err := uc.Tester.Test(ctx, server, port, username, in.Password, tlsMode)
	if err != nil {
		return Output{}, fmt.Errorf("SMTP test failed: %w", err)
	}

	// If this is to become the default, clear the user's existing defaults.
	// Best-effort: a failure just leaves two defaults, which the ordered list
	// tolerates.
	if in.IsDefault {
		_ = uc.Repo.ClearDefaults(ctx, in.UserID)
	}

	cred := models.SmtpCredential{
		UserID:     in.UserID,
		OfficeID:   in.OfficeID,
		SenderName: strings.TrimSpace(in.SenderName),
		Address:    address,
		ReplyTo:    strings.TrimSpace(in.ReplyTo),
		MailServer: server,
		Port:       port,
		TLSMode:    tlsMode,
		Username:   username,
		Password:   in.Password,
		IsDefault:  in.IsDefault,
	}

	if err := uc.Repo.Create(ctx, &cred); err != nil {
		if strings.Contains(err.Error(), "unique") || strings.Contains(err.Error(), "duplicate") {
			return Output{}, ErrDuplicate
		}
		return Output{}, fmt.Errorf("failed to save credential: %w", err)
	}

	// Mirror the new credential into the unified senders directory so the
	// office-scoped sender picker lists it next to the other channels. Best-effort
	// and idempotent (the directory upsert no-ops on an existing identity); a
	// failure here must never undo a successful, server-verified credential save.
	if uc.Directory != nil {
		_ = uc.Directory.Mirror(ctx, models.Sender{
			UserID:       cred.UserID,
			OfficeID:     cred.OfficeID,
			Channel:      models.ChannelEmail.String(),
			Provider:     models.ProviderSMTP.String(),
			Address:      cred.Address,
			DisplayName:  cred.SenderName,
			ReplyTo:      cred.ReplyTo,
			CredentialID: cred.ID,
			IsDefault:    cred.IsDefault,
			Status:       models.SenderActive,
			SentCount:    cred.SentCount,
		})
	}

	return Output{Credential: cred, TestResult: testMsg}, nil
}
