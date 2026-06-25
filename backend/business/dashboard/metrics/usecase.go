// Package metrics is the "dashboard metrics" use-case: it aggregates a user's
// recent email logs into the summary + rates payload behind
// GET /api/v1/dashboard/metrics. Pure application logic — it depends only on the
// dashboard read port and knows nothing about fiber or gorm.
package metrics

import (
	"context"
	"math"
	"time"

	"email-service-app/business/dashboard/_shared/contracts"
)

// UseCase computes the rolling delivery metrics for one user.
type UseCase struct {
	Logs contracts.EmailLogReader
}

// Execute aggregates the user's logs since (now - Days) into the summary + rates
// payload. The aggregation mirrors the legacy stats service verbatim: every row
// counts as one Sent, the boolean outcome flags drive the rest, and the rates
// are two-decimal percentages guarding divide-by-zero.
func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	since := time.Now().AddDate(0, 0, -in.Days)

	logs, err := uc.Logs.ListSince(ctx, in.UserID, since)
	if err != nil {
		return Output{}, err
	}

	var sm Summary
	for _, l := range logs {
		sm.Sent++
		if l.Delivered {
			sm.Delivered++
		}
		if l.Bounced {
			sm.Bounced++
		}
		if l.Failed {
			sm.Failed++
		}
		if l.Viewed {
			sm.Opened++
		}
		if l.Clicked {
			sm.Clicked++
		}
	}

	return Output{
		Summary: sm,
		Rates: Rates{
			DeliveryRate:  pct(sm.Delivered, sm.Sent),
			OpenRate:      pct(sm.Opened, sm.Delivered),
			ClickRate:     pct(sm.Clicked, sm.Delivered),
			BounceRate:    pct(sm.Bounced, sm.Sent),
			ComplaintRate: pct(sm.Complained, sm.Sent),
		},
		TimePeriod: in.Days,
	}, nil
}

// pct rounds num/denom as a two-decimal percentage, guarding divide-by-zero.
func pct(num, denom int) float64 {
	if denom == 0 {
		return 0
	}
	return math.Round((float64(num)/float64(denom)*100)*100) / 100
}
