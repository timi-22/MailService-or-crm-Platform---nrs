package list

import (
	"context"

	"email-service-app/business/crm/_shared/contracts"
)

// UseCase lists contacts for the org-wide shared book, applying the search /
// filter / pagination criteria carried in Input.
type UseCase struct {
	Repo contracts.ContactRepo
}

// Execute runs the contact query and returns the page plus the unfiltered total.
func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	cs, total, err := uc.Repo.List(ctx, contracts.ContactQuery{
		OwnerID:     in.OwnerID,
		Search:      in.Search,
		Status:      in.Status,
		ContactType: in.ContactType,
		State:       in.State,
		TaxOffice:   in.TaxOffice,
		Channel:     in.Channel,
		Tags:        in.Tags,
		Page:        in.Page,
		Limit:       in.Limit,
	})
	if err != nil {
		return Output{}, err
	}
	return Output{Contacts: cs, Total: total, Page: in.Page, Limit: in.Limit}, nil
}
