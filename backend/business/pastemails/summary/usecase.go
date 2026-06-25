// Package summary is the "past emails — summary" use-case behind
// GET /api/v1/past-emails/summary. Pure application logic depending only on the
// pastemails read port.
package summary

import (
	"context"

	"email-service-app/business/pastemails/_shared/contracts"
)

// UseCase tallies a user's lifetime delivery outcomes.
type UseCase struct {
	Logs contracts.EmailLogReader
}

// Execute counts each outcome across all of a user's logs, mirroring the legacy
// stats service: sent is the row count; the rest are conditional flags. The map
// is pre-seeded with every key so the response shape is stable even at zero rows.
func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	logs, _, err := uc.Logs.List(ctx, in.Scope, 1, 999999)
	if err != nil {
		return Output{}, err
	}
	m := map[string]int{"sent": 0, "delivered": 0, "bounced": 0, "failed": 0, "viewed": 0, "clicked": 0}
	for _, l := range logs {
		m["sent"]++
		if l.Delivered {
			m["delivered"]++
		}
		if l.Bounced {
			m["bounced"]++
		}
		if l.Failed {
			m["failed"]++
		}
		if l.Viewed {
			m["viewed"]++
		}
		if l.Clicked {
			m["clicked"]++
		}
	}
	return Output{Summary: m}, nil
}
