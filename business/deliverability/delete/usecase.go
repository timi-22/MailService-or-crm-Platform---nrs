// Package delete is the "remove a suppressed address" use-case behind DELETE
// /api/v1/deliverability/:id. Admin-only (gated at the router). The row is hard-deleted by
// its address — the ledger's natural key — and the send path stops skipping that address
// immediately; the worker re-creates the row on the next failure if it bounces again. A
// miss surfaces as contracts.ErrEntryNotFound for the handler to map to 404.
package delete

import (
	"context"

	"email-service-app/business/deliverability/_shared/contracts"
)

// UseCase wires the deliverability write port (contracts.Remover), satisfied by the same
// EmailDeliverabilityRepo the worker writes failures through and the list page reads back.
// Constructed once at boot, reused per request (holds no per-request state).
type UseCase struct {
	Ledger contracts.Remover
}

func (uc UseCase) Execute(ctx context.Context, in Input) error {
	return uc.Ledger.Delete(ctx, in.Email)
}
