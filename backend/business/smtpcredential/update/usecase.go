// Package update is the "edit a credential" use-case behind
// PUT /api/v1/dashboard/email-addresses/:id. All fields are optional. If the
// server, port, TLS mode, or password change, the connection is re-tested before
// saving. The effective-field resolution and the (legacy) behaviour where an
// omitted tls_mode/port is normalised to its default are preserved verbatim.
package update

import (
	"context"
	"fmt"
	"strings"

	"email-service-app/business/_cores/models"
	"email-service-app/business/smtpcredential/_shared/contracts"
)

type UseCase struct {
	Repo   contracts.Repo
	Tester contracts.Tester
}

func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	cred, err := uc.Repo.FindByID(ctx, in.CredID)
	if err != nil {
		return Output{}, ErrNotFound
	}
	if cred.UserID != in.UserID {
		return Output{}, ErrNotAuthorisedEdit
	}

	// Normalise inputs. NormaliseTLSMode always yields a canonical value, and a
	// zero port is filled with the mode default — so the effective TLS/port
	// below always take the (possibly defaulted) request values, matching the
	// legacy service exactly.
	tlsIn := models.NormaliseTLSMode(in.TLSMode)
	portIn := in.Port
	if portIn == 0 {
		portIn = models.DefaultPort(tlsIn)
	}

	// Decide whether a re-test is needed.
	passwordChanged := in.Password != ""
	serverChanged := in.MailServer != "" && in.MailServer != cred.MailServer
	portChanged := portIn != 0 && portIn != cred.Port
	tlsChanged := tlsIn != "" && tlsIn != cred.TLSMode
	needsRetest := passwordChanged || serverChanged || portChanged || tlsChanged

	// Resolve the effective connection fields.
	effectivePassword := cred.Password
	if passwordChanged {
		effectivePassword = in.Password
	}
	effectiveServer := cred.MailServer
	if in.MailServer != "" {
		effectiveServer = in.MailServer
	}
	effectivePort := cred.Port
	if portIn != 0 {
		effectivePort = portIn
	}
	effectiveTLS := cred.TLSMode
	if tlsIn != "" {
		effectiveTLS = tlsIn
	}
	effectiveUsername := cred.Username
	if in.Username != "" {
		effectiveUsername = in.Username
	}

	var testMsg string
	if needsRetest {
		testMsg, err = uc.Tester.Test(ctx, effectiveServer, effectivePort, effectiveUsername, effectivePassword, effectiveTLS)
		if err != nil {
			return Output{}, fmt.Errorf("SMTP test failed: %w", err)
		}
	}

	// Apply the updates.
	if in.SenderName != "" {
		cred.SenderName = strings.TrimSpace(in.SenderName)
	}
	if in.Address != "" {
		cred.Address = strings.TrimSpace(strings.ToLower(in.Address))
	}
	if in.ReplyTo != "" {
		cred.ReplyTo = strings.TrimSpace(in.ReplyTo)
	}
	cred.MailServer = effectiveServer
	cred.Port = effectivePort
	cred.TLSMode = effectiveTLS
	cred.Username = effectiveUsername
	cred.Password = effectivePassword
	cred.IsDefault = in.IsDefault

	if in.IsDefault {
		_ = uc.Repo.ClearDefaults(ctx, in.UserID)
	}

	if err := uc.Repo.Update(ctx, &cred); err != nil {
		return Output{}, fmt.Errorf("failed to save changes: %w", err)
	}

	return Output{Credential: cred, TestResult: testMsg, PasswordChanged: passwordChanged}, nil
}
