// Package logs is the "past emails — logs" use-case behind
// GET /api/v1/past-emails/logs. Pure application logic depending only on the
// pastemails read port; the HTTP layer owns the row reshaping.
package logs

import (
	"context"

	"email-service-app/business/pastemails/_shared/contracts"
)

// UseCase returns one page of a user's past email logs.
type UseCase struct {
	Logs contracts.EmailLogReader
}

// Execute fetches the page (newest first) and its total count.
func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	rows, total, err := uc.Logs.List(ctx, in.Scope, in.Page, in.Limit)
	if err != nil {
		return Output{}, err
	}
	return Output{Logs: rows, Total: total}, nil
}
