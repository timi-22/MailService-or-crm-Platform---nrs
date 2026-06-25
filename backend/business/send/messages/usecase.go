// Package messages is the "list a campaign's SMS/RCS message logs" use-case —
// the read side of the message dispatch pipeline, behind GET /api/v1/messages.
// usecase.go holds the pure application logic: it depends only on the send
// feature contracts and knows nothing about fiber or gorm.
package messages

import (
	"context"

	"email-service-app/business/send/_shared/contracts"
)

// UseCase wires the ports the list flow needs. Constructed once at boot and
// reused per request.
type UseCase struct {
	Logs contracts.MessageLogRepo
}

// Execute returns one page of the campaign's message logs plus the total.
func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	if in.CampaignID == "" {
		return Output{}, ErrMissingCampaign
	}
	logs, total, err := uc.Logs.ListByCampaign(ctx, in.CampaignID, in.Page, in.Limit)
	if err != nil {
		return Output{}, err
	}
	return Output{Logs: logs, Total: total}, nil
}
