// Package metrics is the "dashboard summary" use-case: it aggregates a user's
// all-time email outcomes + SMS send volume into the summary + rates payload
// behind GET /api/v1/dashboard/metrics. Pure application logic — it depends only
// on the dashboard read ports and knows nothing about fiber or gorm.
package metrics

import (
	"context"
	"math"

	"email-service-app/business/dashboard/_shared/contracts"
)

// UseCase computes the all-time delivery summary for one user across the email
// and non-email (sms/rcs) channels.
type UseCase struct {
	Emails   contracts.EmailLogReader
	Messages contracts.MessageLogReader
}

// Execute reads the user's all-time email outcome counts + SMS send volume and
// derives the delivery / bounce rates (two-decimal percentages, divide-by-zero
// guarded). Both reads are grouped aggregates — no per-row materialisation.
func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	c, err := uc.Emails.CountAll(ctx, in.UserID)
	if err != nil {
		return Output{}, err
	}
	smsSent, err := uc.Messages.CountSentAll(ctx, in.UserID)
	if err != nil {
		return Output{}, err
	}

	return Output{
		Summary: Summary{
			Sent:      c.Sent,
			SMSSent:   smsSent,
			Delivered: c.Delivered,
			Bounced:   c.Bounced,
			Failed:    c.Failed,
		},
		Rates: Rates{
			DeliveryRate: pct(c.Delivered, c.Sent),
			BounceRate:   pct(c.Bounced, c.Sent),
		},
	}, nil
}

// pct rounds num/denom as a two-decimal percentage, guarding divide-by-zero.
func pct(num, denom int) float64 {
	if denom == 0 {
		return 0
	}
	return math.Round((float64(num)/float64(denom)*100)*100) / 100
}
