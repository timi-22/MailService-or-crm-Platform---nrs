package list

import (
	"context"

	"email-service-app/business/crm/_shared/contracts"
)

// UseCase lists consultants for the org-wide shared directory, applying the
// search / filter / pagination criteria carried in Input.
type UseCase struct {
	Repo contracts.ConsultantRepo
}

// Execute runs the consultant query and returns the page plus the unfiltered total.
func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	cs, total, err := uc.Repo.List(ctx, contracts.ConsultantQuery{
		OwnerID:   in.OwnerID,
		Search:    in.Search,
		Status:    in.Status,
		State:     in.State,
		TaxOffice: in.TaxOffice,
		Page:      in.Page,
		Limit:     in.Limit,
	})
	if err != nil {
		return Output{}, err
	}
	return Output{Consultants: cs, Total: total, Page: in.Page, Limit: in.Limit}, nil
}
