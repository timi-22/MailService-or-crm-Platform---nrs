// Package metrics is the "dashboard summary" use-case. It assembles a campaign-framed
// overview behind GET /api/v1/dashboard/metrics: the all-time headline (campaign tally +
// send/deliver/click volume + derived rates), the top campaigns by deliverability, and the
// recent-activity feed. Pure application logic — it depends only on the dashboard read
// ports and knows nothing about fiber or gorm.
package metrics

import (
	"context"
	"math"

	"email-service-app/business/dashboard/_shared/contracts"
)

// How many rows each campaign-centric list returns. Kept small so the dashboard stays the
// compact overview the README asks for rather than a paginated table.
const (
	topCampaignsLimit   = 5
	recentActivityLimit = 8
)

// UseCase computes the campaign-framed dashboard for one user. Emails/Messages back the
// headline volume; Campaigns backs the tally and the two campaign-centric lists.
type UseCase struct {
	Emails    contracts.EmailLogReader
	Messages  contracts.MessageLogReader
	Campaigns contracts.CampaignReader
}

// Execute reads the user's all-time email outcomes, SMS volume, campaign tally, top
// campaigns by deliverability, and recent campaigns, then derives the headline rates
// (two-decimal percentages over Sent, divide-by-zero guarded). The email/SMS reads are
// grouped aggregates; the two lists are bounded by the limits above.
func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	counts, err := uc.Emails.CountAll(ctx, in.UserID)
	if err != nil {
		return Output{}, err
	}
	smsSent, err := uc.Messages.CountSentAll(ctx, in.UserID)
	if err != nil {
		return Output{}, err
	}
	campaigns, err := uc.Campaigns.CountByUser(ctx, in.UserID)
	if err != nil {
		return Output{}, err
	}
	top, err := uc.Campaigns.TopByDeliverability(ctx, in.UserID, topCampaignsLimit)
	if err != nil {
		return Output{}, err
	}
	recent, err := uc.Campaigns.RecentByUser(ctx, in.UserID, recentActivityLimit)
	if err != nil {
		return Output{}, err
	}

	topOut := make([]TopCampaign, 0, len(top))
	for _, t := range top {
		topOut = append(topOut, TopCampaign{
			ID:           t.CampaignID,
			Tag:          t.Tag,
			Subject:      t.Subject,
			Channel:      t.Channel,
			Sent:         t.Sent,
			Delivered:    t.Delivered,
			DeliveryRate: pct(t.Delivered, t.Sent),
		})
	}

	recentOut := make([]ActivityItem, 0, len(recent))
	for _, c := range recent {
		recentOut = append(recentOut, ActivityItem{
			ID:        c.ID,
			Tag:       c.Tag,
			Subject:   c.Subject,
			Channel:   c.Channel,
			Status:    c.Status,
			SentCount: c.SentCount,
			Total:     c.Total,
			CreatedAt: c.CreatedAt,
		})
	}

	return Output{
		Headline: Headline{
			Campaigns:    campaigns,
			Sent:         counts.Sent,
			Delivered:    counts.Delivered,
			Clicked:      counts.Clicked,
			SMSSent:      smsSent,
			DeliveryRate: pct(counts.Delivered, counts.Sent),
			ClickRate:    pct(counts.Clicked, counts.Sent),
		},
		TopCampaigns: topOut,
		Recent:       recentOut,
	}, nil
}

// pct rounds num/denom as a two-decimal percentage, guarding divide-by-zero.
func pct(num, denom int) float64 {
	if denom == 0 {
		return 0
	}
	return math.Round((float64(num)/float64(denom)*100)*100) / 100
}
