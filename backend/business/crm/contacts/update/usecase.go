package update

import (
	"context"
	"strings"
	"time"

	"email-service-app/business/_cores/models"
	"email-service-app/business/_cores/ports"
	"email-service-app/business/crm/_shared/contracts"
)

// UseCase loads an existing contact, overwrites the fields the caller supplied,
// persists it, and (best-effort) records a "contact updated" activity.
type UseCase struct {
	Repo     contracts.ContactRepo
	Activity ports.ActivityRecorder // optional
}

// Execute applies the partial update. Only non-nil Input fields overwrite the
// stored contact, so omitted keys keep their current value.
func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	contact, err := uc.Repo.FindByID(ctx, in.ID)
	if err != nil {
		return Output{}, err
	}

	if in.FullName != nil {
		contact.FullName = *in.FullName
	}
	if in.Email != nil {
		contact.Email = *in.Email
	}
	if in.Phone != nil {
		contact.Phone = *in.Phone
	}
	if in.TIN != nil {
		contact.TIN = *in.TIN
	}
	if in.Company != nil {
		contact.Company = *in.Company
	}
	if in.Title != nil {
		contact.Title = *in.Title
	}
	if in.TaxOffice != nil {
		contact.TaxOffice = *in.TaxOffice
	}
	if in.State != nil {
		contact.State = *in.State
	}
	if in.Address != nil {
		contact.Address = *in.Address
	}
	if in.ContactType != nil {
		contact.ContactType = *in.ContactType
	}
	if in.Status != nil {
		contact.Status = *in.Status
	}
	if in.PreferredChannel != nil {
		contact.PreferredChannel = *in.PreferredChannel
	}
	if in.Tags != nil {
		contact.Tags = *in.Tags
	}
	if in.Summary != nil {
		contact.Summary = *in.Summary
	}
	if in.OwnerID != nil {
		contact.OwnerID = *in.OwnerID
	}

	if strings.TrimSpace(contact.FullName) == "" {
		return Output{}, ErrMissingFields
	}

	if err := uc.Repo.Update(ctx, &contact); err != nil {
		return Output{}, err
	}

	if uc.Activity != nil {
		uc.Activity.Record(ctx, models.Activity{
			ContactID:  contact.ID,
			Type:       models.ActivityContactUpdated,
			Title:      "Contact updated",
			ActorID:    in.ActorID,
			ActorTag:   in.ActorTag,
			OccurredAt: time.Now(),
		})
	}

	return Output{Contact: contact}, nil
}
