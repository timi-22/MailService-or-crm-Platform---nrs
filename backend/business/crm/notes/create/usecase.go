package create

import (
	"context"
	"strings"
	"time"

	"email-service-app/business/_cores/models"
	"email-service-app/business/_cores/ports"
	"email-service-app/business/crm/_shared/contracts"
)

// UseCase attaches a note to a contact and, best-effort, records a "note added"
// activity on the timeline.
type UseCase struct {
	Repo     contracts.NoteRepo
	Activity ports.ActivityRecorder // optional
}

// Execute validates and persists the note.
func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	if strings.TrimSpace(in.Body) == "" {
		return Output{}, ErrEmptyBody
	}

	note := models.Note{
		ContactID: in.ContactID,
		AuthorID:  in.AuthorID,
		AuthorTag: in.AuthorTag,
		Body:      in.Body,
		Pinned:    in.Pinned,
	}

	if err := uc.Repo.Create(ctx, &note); err != nil {
		return Output{}, err
	}

	if uc.Activity != nil {
		uc.Activity.Record(ctx, models.Activity{
			ContactID:  note.ContactID,
			Type:       models.ActivityNoteAdded,
			Title:      "Note added",
			ActorID:    in.AuthorID,
			ActorTag:   in.AuthorTag,
			OccurredAt: time.Now(),
		})
	}

	return Output{Note: note}, nil
}
