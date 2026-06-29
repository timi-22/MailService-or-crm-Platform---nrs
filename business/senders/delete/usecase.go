// Package delete is the "remove a sender" use-case behind DELETE
// /api/v1/senders/:id. Admin-only (gated at the router). The directory row and any
// linked SMTP credential are hard-deleted together by the Manager — there is no
// soft-delete, so the (channel, provider, address) identity frees immediately for
// re-add. :id is a SENDER directory id.
package delete

import (
	"context"

	"email-service-app/business/senders/_shared/contracts"
)

// UseCase wires the senders write port. Constructed once at boot, reused per
// request (holds no per-request state).
type UseCase struct {
	Manager contracts.Manager
}

func (uc UseCase) Execute(ctx context.Context, in Input) error {
	return uc.Manager.Delete(ctx, in.SenderID)
}
