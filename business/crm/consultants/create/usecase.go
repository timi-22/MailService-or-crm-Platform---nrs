package create

import (
	"context"
	"strings"

	"email-service-app/business/_cores/models"
	"email-service-app/business/crm/_shared/contracts"
)

// UseCase creates a new consultant in the shared directory. Unlike a contact, a
// consultant carries no contact-timeline activity (the timeline is ContactID-keyed),
// so this path is a plain persist with the manual-entry defaults.
type UseCase struct {
	Repo contracts.ConsultantRepo
}

// Execute validates and persists the consultant, applying the manual-entry defaults.
func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	full := strings.TrimSpace(in.FullName)
	if full == "" || (strings.TrimSpace(in.Email) == "" && strings.TrimSpace(in.Phone) == "") {
		return Output{}, ErrMissingFields
	}

	status := in.Status
	if status == "" {
		status = models.ConsultantStatusActive
	}

	consultant := models.Consultant{
		OwnerID:   in.OwnerID,
		FullName:  full,
		Email:     in.Email,
		Phone:     in.Phone,
		TIN:       in.TIN,
		Firm:      in.Firm,
		Title:     in.Title,
		TaxOffice: in.TaxOffice,
		State:     in.State,
		Address:   in.Address,
		Status:    status,
		Source:    models.ConsultantSourceManual,
		Summary:   in.Summary,
		CreatedBy: in.ActorTag,
	}

	if err := uc.Repo.Create(ctx, &consultant); err != nil {
		return Output{}, err
	}
	return Output{Consultant: consultant}, nil
}
