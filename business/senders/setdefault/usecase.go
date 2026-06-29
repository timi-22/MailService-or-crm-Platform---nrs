// Package setdefault is the "make this sender the default" use-case behind
// PUT /api/v1/senders/:id/default. It enforces the one policy the repo can't: only
// an ACTIVE sender (today, a server-verified Email·SMTP one) may hold the default
// slot — the untested HTTP-gateway senders are disabled and rejected here. The
// single-default flip and any credential lock-step are the Manager's job.
package setdefault

import (
	"context"
	"strings"

	"email-service-app/business/_cores/models"
	"email-service-app/business/senders/_shared/contracts"
)

// UseCase wires the senders write port. Constructed once at boot, reused per
// request (holds no per-request state).
type UseCase struct {
	Manager contracts.Manager
}

func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	current, err := uc.Manager.Get(ctx, in.SenderID)
	if err != nil {
		return Output{}, err
	}
	if current.Status != models.SenderActive {
		return Output{}, ErrSenderNotActive
	}

	sender, err := uc.Manager.SetDefault(ctx, in.SenderID, strings.TrimSpace(in.ReplyTo))
	if err != nil {
		return Output{}, err
	}
	return Output{Sender: sender}, nil
}
