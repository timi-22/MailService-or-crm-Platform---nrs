// Package add is the "register a non-SMTP sender" use-case behind POST
// /api/v1/senders. The sender is saved INACTIVE (status disabled): the
// HTTP-gateway channels (mailgun / sms / rcs) have no credential-test path yet, so
// the directory row exists for management but is never offered to a send until an
// admin verifies it. Email·SMTP is rejected here — it owns the test-and-add path.
package add

import (
	"context"
	"strings"

	"email-service-app/business/_cores/models"
	"email-service-app/business/senders/_shared/contracts"
)

// warningMessage is the README-mandated notice returned after saving a non-SMTP
// sender, steering the admin back to the only working channel.
const warningMessage = "Credentials not yet tested — sender unavailable. Please default to Email (SMTP)."

// UseCase wires the senders write port. Constructed once at boot, reused per
// request (holds no per-request state).
type UseCase struct {
	Manager contracts.Manager
}

func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	channel := models.NormalizeChannel(in.Channel)
	provider := models.NormalizeProvider(in.Provider, channel)

	// Email·SMTP is the one channel with a server-probe path; it must not be
	// registered blind here.
	if channel == models.ChannelEmail && provider == models.ProviderSMTP {
		return Output{}, ErrUseTestAndAdd
	}

	address := strings.TrimSpace(in.Address)
	if address == "" {
		return Output{}, ErrAddressRequired
	}
	displayName := strings.TrimSpace(in.DisplayName)
	if displayName == "" {
		return Output{}, ErrDisplayNameRequired
	}

	sender := models.Sender{
		UserID:      in.UserID,
		Channel:     channel.String(),
		Provider:    provider.String(),
		Address:     address,
		DisplayName: displayName,
		ReplyTo:     strings.TrimSpace(in.ReplyTo),
		IsDefault:   false,
		Status:      models.SenderDisabled,
	}

	saved, err := uc.Manager.Add(ctx, sender)
	if err != nil {
		return Output{}, err
	}
	return Output{Sender: saved, Warning: warningMessage}, nil
}
