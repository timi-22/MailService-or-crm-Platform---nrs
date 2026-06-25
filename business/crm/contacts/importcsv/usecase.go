package importcsv

import (
	"context"
	"strings"

	"email-service-app/business/_cores/models"
	"email-service-app/business/crm/_shared/contracts"
)

// UseCase bulk-imports contacts from a parsed CSV payload, skipping blank rows
// and applying import defaults.
type UseCase struct {
	Repo contracts.ContactRepo
}

// Execute builds the contact set (dropping rows with no full_name, email or
// phone) and bulk-inserts it, returning the inserted count.
func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	contacts := make([]models.Contact, 0, len(in.Rows))
	for _, r := range in.Rows {
		if strings.TrimSpace(r.FullName) == "" &&
			strings.TrimSpace(r.Email) == "" &&
			strings.TrimSpace(r.Phone) == "" {
			continue
		}

		status := r.Status
		if status == "" {
			status = models.ContactStatusActive
		}

		contacts = append(contacts, models.Contact{
			FullName:    r.FullName,
			Email:       r.Email,
			Phone:       r.Phone,
			TIN:         r.TIN,
			Company:     r.Company,
			Title:       r.Title,
			TaxOffice:   r.TaxOffice,
			State:       r.State,
			ContactType: r.ContactType,
			Status:      status,
			Source:      "import",
			CreatedBy:   in.ActorTag,
		})
	}

	if len(contacts) == 0 {
		return Output{Imported: 0}, nil
	}

	count, err := uc.Repo.BulkCreate(ctx, contacts)
	if err != nil {
		return Output{}, err
	}
	return Output{Imported: count}, nil
}
