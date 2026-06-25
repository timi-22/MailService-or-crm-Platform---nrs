// Package grouped is the "past emails — grouped" use-case behind
// GET /api/v1/past-emails/grouped. Pure application logic depending only on the
// pastemails read port.
package grouped

import (
	"context"

	"email-service-app/business/pastemails/_shared/contracts"
)

// UseCase groups a user's logs by subject.
type UseCase struct {
	Logs contracts.EmailLogReader
}

// Execute groups all of a user's logs by subject, preserving first-seen order and
// counting sent/delivered per group — mirroring the legacy stats service. The
// from_address of each group is taken from its first-seen log.
func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	logs, _, err := uc.Logs.List(ctx, in.Scope, 1, 999999)
	if err != nil {
		return Output{}, err
	}

	order := []string{}
	gmap := map[string]*LogGroup{}
	for _, l := range logs {
		k := l.Subject
		if _, ok := gmap[k]; !ok {
			gmap[k] = &LogGroup{Subject: k, FromAddress: l.FromAddress}
			order = append(order, k)
		}
		g := gmap[k]
		g.Sent++
		if l.Delivered {
			g.Delivered++
		}
		g.Logs = append(g.Logs, l)
	}

	out := make([]LogGroup, 0, len(order))
	for _, k := range order {
		out = append(out, *gmap[k])
	}
	return Output{Groups: out}, nil
}
