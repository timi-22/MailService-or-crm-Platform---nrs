// Package get is the "get campaign" use-case behind GET /api/v1/campaigns/:id.
// Pure application logic depending only on the campaign read port.
package get

import (
	"context"

	"email-service-app/business/campaign/_shared/contracts"
)

// UseCase loads one campaign by id.
type UseCase struct {
	Repo contracts.Repo
}

// Execute resolves the campaign. Any repo error is normalised to
// ErrCampaignNotFound so the HTTP layer answers 404 with the legacy message —
// matching the legacy service, which collapsed every lookup failure to
// "campaign not found". There is deliberately no ownership check (legacy parity).
func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	c, err := uc.Repo.FindByID(ctx, in.ID)
	if err != nil {
		return Output{}, contracts.ErrCampaignNotFound
	}
	return Output{Campaign: c}, nil
}
