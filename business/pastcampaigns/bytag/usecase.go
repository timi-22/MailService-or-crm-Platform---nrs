// Package bytag is the Past Campaigns "group by tag" drill-down use-case behind
// GET /api/v1/past-campaigns/by-tag: one page of the campaigns filed under a tag,
// newest first.
package bytag

import (
	"context"

	"email-service-app/business/pastcampaigns/_shared/contracts"
)

// UseCase lists one tag's campaigns.
type UseCase struct {
	Reader contracts.Reader
}

// Execute fetches the page and its total count for the given tag.
func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	rows, total, err := uc.Reader.ListCampaignsByTag(ctx, in.Tag, in.Page, in.Limit)
	if err != nil {
		return Output{}, err
	}
	return Output{Campaigns: rows, Total: total}, nil
}
