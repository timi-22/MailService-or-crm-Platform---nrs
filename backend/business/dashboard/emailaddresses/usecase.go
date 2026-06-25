// Package emailaddresses is the "dashboard top senders" use-case behind
// GET /api/v1/dashboard/email-addresses. Pure application logic depending only on
// the dashboard read port.
package emailaddresses

import (
	"context"

	"email-service-app/business/dashboard/_shared/contracts"
)

// UseCase returns the dashboard's top-senders list.
type UseCase struct {
	Senders contracts.SenderReader
}

// Execute returns the global top senders for a superadmin, otherwise the
// requesting user's own — mirroring the legacy stats service.
func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	if in.IsSuperAdmin {
		rows, err := uc.Senders.TopSendersGlobal(ctx, in.Limit)
		if err != nil {
			return Output{}, err
		}
		return Output{Addresses: rows}, nil
	}
	rows, err := uc.Senders.TopSendersByUser(ctx, in.UserID, in.Limit)
	if err != nil {
		return Output{}, err
	}
	return Output{Addresses: rows}, nil
}
