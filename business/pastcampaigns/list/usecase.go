// Package list is the Past Campaigns "list" tab use-case behind
// GET /api/v1/past-campaigns/logs. Pure application logic over the unified read
// port; the HTTP layer owns query parsing + the pagination envelope.
package list

import (
	"context"

	"email-service-app/business/pastcampaigns/_shared/contracts"
)

// UseCase returns one filtered, sorted page of the unified log.
type UseCase struct {
	Reader contracts.Reader
}

// Execute fetches the page and its total matching count.
func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	rows, total, err := uc.Reader.ListLogs(ctx, in.Filter)
	if err != nil {
		return Output{}, err
	}
	return Output{Logs: rows, Total: total}, nil
}
