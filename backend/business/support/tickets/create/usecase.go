// Package create is the "raise a ticket" use-case behind
// POST /api/v1/support/tickets. It mints a human-readable reference, stamps the
// SLA clock from the priority budget, persists the case OPEN, and (best-effort)
// emits a ticket_raised timeline activity. Pure application logic depending only
// on the support ticket port plus the optional cross-cutting activity port.
package create

import (
	"context"
	"time"

	"email-service-app/business/_cores/models"
	"email-service-app/business/_cores/ports"
	"email-service-app/business/support/_shared/contracts"
)

// UseCase raises a new support ticket.
//
// Activity is OPTIONAL — when nil the timeline side-effect is skipped; when set
// it is fire-and-forget and must never fail the request.
type UseCase struct {
	Repo     contracts.TicketRepo
	Activity ports.ActivityRecorder
}

// Execute validates, stamps SLA + reference, persists, and records the event.
func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	if in.Subject == "" {
		return Output{}, ErrMissingSubject
	}

	priority := in.Priority
	if priority == "" {
		priority = models.TicketPriorityMedium
	}

	reference, err := uc.Repo.NextReference(ctx)
	if err != nil {
		return Output{}, err
	}

	now := time.Now()
	t := models.Ticket{
		ReferenceNo:   reference,
		ContactID:     in.ContactID,
		ContactName:   in.ContactName,
		ContactEmail:  in.ContactEmail,
		ContactPhone:  in.ContactPhone,
		TIN:           in.TIN,
		TaxOffice:     in.TaxOffice,
		Subject:       in.Subject,
		Description:   in.Description,
		Category:      in.Category,
		Status:        models.TicketStatusOpen,
		Priority:      priority,
		Channel:       in.Channel,
		SLAStart:      now,
		SLADue:        now.Add(time.Duration(models.SLAHoursForPriority(priority)) * time.Hour),
		CreatedBy:     in.CreatedBy,
		CreatedByName: in.CreatedByName,
	}

	if err := uc.Repo.Create(ctx, &t); err != nil {
		return Output{}, err
	}

	if uc.Activity != nil {
		uc.Activity.Record(ctx, models.Activity{
			Type:       models.ActivityTicketRaised,
			Title:      "Ticket raised: " + in.Subject,
			ContactID:  in.ContactID,
			TicketID:   t.ID,
			Channel:    in.Channel,
			ActorID:    in.CreatedBy,
			ActorTag:   in.CreatedByName,
			OccurredAt: now,
		})
	}

	return Output{Ticket: t}, nil
}
