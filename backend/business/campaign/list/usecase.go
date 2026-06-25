// Package list is the "list campaigns" use-case behind GET /api/v1/campaigns.
// Pure application logic depending only on the campaign read port.
package list

import (
	"context"

	"email-service-app/business/campaign/_shared/contracts"
)

// UseCase returns one page of a user's campaigns.
type UseCase struct {
	Repo contracts.Repo
}

// Execute fetches the page; the HTTP layer attaches pagination metadata.
func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	campaigns, total, err := uc.Repo.ListForUser(ctx, in.UserID, in.Page, in.Limit)
	if err != nil {
		return Output{}, err
	}
	return Output{Campaigns: campaigns, Total: total}, nil
}
