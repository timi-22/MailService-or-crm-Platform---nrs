// Package detail is the Past Campaigns detail-modal use-case behind
// GET /api/v1/past-campaigns/logs/:channel/:id. It fetches one per-recipient log
// row in full — datetime sent/delivered/clicked, subject, the body exactly as
// sent, and the failure reason — from the source table the channel selects.
package detail

import (
	"context"

	"email-service-app/business/pastcampaigns/_shared/contracts"
)

// UseCase fetches one log row's full detail through the unified read port.
type UseCase struct {
	Reader contracts.Reader
}

// Execute returns the detail, surfacing contracts.ErrLogNotFound when no row
// matches the (channel, id) so the transport can map it to 404.
func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	d, err := uc.Reader.GetLog(ctx, in.Channel, in.ID)
	if err != nil {
		return Output{}, err
	}
	return Output{Detail: d}, nil
}
