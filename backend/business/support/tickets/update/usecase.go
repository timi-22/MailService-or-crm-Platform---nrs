// Package update is the "edit a ticket" use-case behind
// PUT /api/v1/support/tickets/:id. It loads the case, applies only the fields
// present in the request, runs the lifecycle transitions (SLA recompute on a
// priority change, assignment stamping, resolution / closure stamping, rating),
// persists, and (best-effort) emits a ticket_resolved timeline activity. Pure
// application logic depending only on the support ticket port plus the optional
// cross-cutting activity port.
package update

import (
	"context"
	"time"

	"email-service-app/business/_cores/models"
	"email-service-app/business/_cores/ports"
	"email-service-app/business/support/_shared/contracts"
)

// UseCase edits an existing support ticket.
//
// Activity is OPTIONAL — when nil the timeline side-effect is skipped; when set
// it is fire-and-forget and must never fail the request.
type UseCase struct {
	Repo     contracts.TicketRepo
	Activity ports.ActivityRecorder
}

// Execute loads the ticket, applies the provided fields + transitions, and saves.
func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	t, err := uc.Repo.FindByID(ctx, in.ID)
	if err != nil {
		return Output{}, err
	}

	now := time.Now()
	justResolved := false

	if in.Category != nil {
		t.Category = *in.Category
	}

	// Priority change recomputes the SLA due date off the original SLA start.
	if in.Priority != nil && *in.Priority != t.Priority {
		t.Priority = *in.Priority
		t.SLADue = t.SLAStart.Add(time.Duration(models.SLAHoursForPriority(t.Priority)) * time.Hour)
	}

	if in.AssignedToName != nil {
		t.AssignedToName = *in.AssignedToName
	}
	// First-time assignment stamps who/when.
	if in.AssignedTo != nil {
		wasUnassigned := t.AssignedTo == ""
		t.AssignedTo = *in.AssignedTo
		if wasUnassigned && t.AssignedTo != "" {
			t.AssignedAt = &now
			t.AssignedBy = in.ActorID
		}
	}

	if in.ResolutionNotes != nil {
		t.ResolutionNotes = *in.ResolutionNotes
	}

	if in.Status != nil {
		t.Status = *in.Status
		switch t.Status {
		case models.TicketStatusResolved:
			t.ResolvedAt = &now
			t.ResolvedBy = in.ActorID
			justResolved = true
		case models.TicketStatusClosed:
			t.ClosedAt = &now
		}
	}

	// Rating is a 1–5 satisfaction score set on resolution.
	if in.Rating != nil && *in.Rating >= 1 && *in.Rating <= 5 {
		r := *in.Rating
		t.Rating = &r
	}

	if err := uc.Repo.Update(ctx, &t); err != nil {
		return Output{}, err
	}

	if justResolved && uc.Activity != nil {
		uc.Activity.Record(ctx, models.Activity{
			Type:       models.ActivityTicketResolved,
			Title:      "Ticket resolved: " + t.Subject,
			ContactID:  t.ContactID,
			TicketID:   t.ID,
			Channel:    t.Channel,
			ActorID:    in.ActorID,
			ActorTag:   in.ActorName,
			OccurredAt: now,
		})
	}

	return Output{Ticket: t}, nil
}
