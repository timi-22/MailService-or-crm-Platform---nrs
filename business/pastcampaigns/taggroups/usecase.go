// Package taggroups is the Past Campaigns "group by tag" tab's top-level use-case
// behind GET /api/v1/past-campaigns/tag-groups: the distinct campaign tags, each
// with its campaign/recipient/sent totals.
package taggroups

import (
	"context"

	"email-service-app/business/pastcampaigns/_shared/contracts"
)

// UseCase lists the tag groups.
type UseCase struct {
	Reader contracts.Reader
}

// Execute fetches the tag groups.
func (uc UseCase) Execute(ctx context.Context, _ Input) (Output, error) {
	groups, err := uc.Reader.ListTagGroups(ctx)
	if err != nil {
		return Output{}, err
	}
	return Output{Groups: groups}, nil
}
