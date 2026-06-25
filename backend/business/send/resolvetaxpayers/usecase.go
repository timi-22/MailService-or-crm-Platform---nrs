// Package resolvetaxpayers is the audience-builder use-case behind
// GET /api/v1/send-email/taxpayers. It turns a recipient filter (office multi-select,
// state, TIN, free-text) into the matching taxpayers — the recipient list the send
// path dispatches to — plus the full match total so the UI can offer "add all N".
// It reads the LOCAL taxpayer cache, so resolving a filter never touches firs_*.
package resolvetaxpayers

import (
	"context"

	"email-service-app/business/send/_shared/contracts"
)

type UseCase struct {
	Taxpayers contracts.TaxpayerAudienceRepo
}

func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	rows, total, err := uc.Taxpayers.Search(ctx, in.Filter)
	if err != nil {
		return Output{}, err
	}
	return Output{Taxpayers: rows, Total: total}, nil
}
