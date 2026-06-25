// Package listsenders is the "list my sender addresses" use-case behind
// GET /api/v1/send-email/senders. It returns the user's SMTP credentials in the
// sender-picker order (default first, then most-used); secrets are stripped on
// serialisation by json:"-" on the domain model.
package listsenders

import (
	"context"

	"email-service-app/business/send/_shared/contracts"
)

type UseCase struct {
	Senders contracts.SenderRepo
}

func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	senders, err := uc.Senders.ListByUser(ctx, in.UserID)
	if err != nil {
		return Output{}, err
	}
	return Output{Senders: senders}, nil
}
