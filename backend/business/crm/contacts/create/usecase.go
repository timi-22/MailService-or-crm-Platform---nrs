package create

import (
	"context"
	"strings"
	"time"

	"email-service-app/business/_cores/models"
	"email-service-app/business/_cores/ports"
	"email-service-app/business/crm/_shared/contracts"
)

// UseCase creates a new contact in the shared book and, best-effort, records a
// "contact created" activity on the timeline.
type UseCase struct {
	Repo     contracts.ContactRepo
	Activity ports.ActivityRecorder // optional; guard every use with a nil check
}

// Execute validates and persists the contact, applying the manual-entry defaults.
func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	full := strings.TrimSpace(in.FullName)
	if full == "" || (strings.TrimSpace(in.Email) == "" && strings.TrimSpace(in.Phone) == "") {
		return Output{}, ErrMissingFields
	}

	status := in.Status
	if status == "" {
		status = models.ContactStatusActive
	}

	contact := models.Contact{
		OwnerID:          in.OwnerID,
		FullName:         full,
		Email:            in.Email,
		Phone:            in.Phone,
		TIN:              in.TIN,
		Company:          in.Company,
		Title:            in.Title,
		TaxOffice:        in.TaxOffice,
		State:            in.State,
		Address:          in.Address,
		ContactType:      in.ContactType,
		Status:           status,
		PreferredChannel: in.PreferredChannel,
		Tags:             in.Tags,
		Source:           "manual",
		Summary:          in.Summary,
		CreatedBy:        in.ActorTag,
	}

	if err := uc.Repo.Create(ctx, &contact); err != nil {
		return Output{}, err
	}

	if uc.Activity != nil {
		uc.Activity.Record(ctx, models.Activity{
			ContactID:  contact.ID,
			Type:       models.ActivityContactCreated,
			Title:      "Contact created",
			ActorID:    in.ActorID,
			ActorTag:   in.ActorTag,
			OccurredAt: time.Now(),
		})
	}

	return Output{Contact: contact}, nil
}
