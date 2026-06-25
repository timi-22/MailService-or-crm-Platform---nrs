package list

import (
	"context"

	"email-service-app/business/crm/_shared/contracts"
)

// UseCase lists the unified contacts directory (the synced taxpayer roll UNION the
// locally-managed consultants), applying the search / filter / pagination criteria
// carried in Input.
type UseCase struct {
	Repo contracts.DirectoryRepo
}

// Execute runs the directory query and returns the page plus the unfiltered total.
func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	entries, total, err := uc.Repo.List(ctx, contracts.DirectoryQuery{
		Search:    in.Search,
		Type:      in.Type,
		Status:    in.Status,
		State:     in.State,
		TaxOffice: in.TaxOffice,
		Page:      in.Page,
		Limit:     in.Limit,
	})
	if err != nil {
		return Output{}, err
	}
	return Output{Entries: entries, Total: total, Page: in.Page, Limit: in.Limit}, nil
}
