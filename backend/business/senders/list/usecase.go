// Package list is the "list senders directory" use-case behind GET
// /api/v1/senders. It returns the office-scoped, channel/provider-filtered sender
// identities (smtp / mailgun / sms / rcs) in picker order — default first, then
// most-used. Pure application logic depending only on the senders read port; the
// HTTP transport builds the office scope and the concrete adapter is constructed
// at the runtime composition root.
package list

import (
	"context"

	"email-service-app/business/senders/_shared/contracts"
)

// UseCase wires the read port the list flow needs. Constructed once at boot and
// reused per request (holds no per-request state).
type UseCase struct {
	Repo contracts.Repo
}

// Execute returns the directory page within the caller's office scope, filtered
// by the optional channel/provider.
func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	senders, err := uc.Repo.List(ctx, contracts.Query{
		Scope:    in.Scope,
		Channel:  in.Channel,
		Provider: in.Provider,
	})
	if err != nil {
		return Output{}, err
	}
	return Output{Senders: senders}, nil
}
