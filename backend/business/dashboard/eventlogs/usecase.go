// Package eventlogs is the "dashboard event logs" use-case behind
// GET /api/v1/dashboard/event-logs. Pure application logic depending only on the
// dashboard read port.
package eventlogs

import (
	"context"

	"email-service-app/business/dashboard/_shared/contracts"
)

// UseCase builds the recent-events view for one user.
type UseCase struct {
	Logs contracts.EmailLogReader
}

// Execute maps the user's most recent logs into display rows, mirroring the
// legacy stats service: the event is the status, the detail prefers the error
// reason then a generic "Message accepted" for delivered mail, and the timestamp
// formats sent_at. (sent_at is set on every row at dispatch, so the legacy's
// unconditional format is preserved here.)
func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	logs, err := uc.Logs.RecentEvents(ctx, in.UserID, in.Limit)
	if err != nil {
		return Output{}, err
	}
	out := make([]EventLog, 0, len(logs))
	for _, l := range logs {
		ts := l.SentAt
		details := ""
		if l.ErrorReason != "" {
			details = l.ErrorReason
		} else if l.Delivered {
			details = "Message accepted"
		}
		out = append(out, EventLog{
			Timestamp: ts.Format("2006-01-02 15:04:05"),
			Recipient: l.ToAddress,
			Event:     l.Status,
			Details:   details,
		})
	}
	return Output{Events: out}, nil
}
