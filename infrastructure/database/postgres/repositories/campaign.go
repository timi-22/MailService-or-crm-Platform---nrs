package repositories

import (
	"context"
	"errors"
	"time"

	domain "email-service-app/business/_cores/models"
	campaigncontracts "email-service-app/business/campaign/_shared/contracts"
	dashboardcontracts "email-service-app/business/dashboard/_shared/contracts"
	"email-service-app/business/send/_shared/contracts"
	"email-service-app/infrastructure/database/postgres/mappers"
	pmodels "email-service-app/infrastructure/database/postgres/models"

	"gorm.io/gorm"
)

// CampaignRepo is the GORM-backed adapter for the send feature's campaign port.
// It speaks the domain model on its surface and keeps GORM types out of the
// use-cases. The same concrete type also backs the campaign feature's read port
// (ListForUser / FindByID) behind the /campaigns views.
type CampaignRepo struct {
	db *gorm.DB
}

// Compile-time proof the adapter satisfies every business-owned port it backs.
var (
	_ contracts.CampaignRepo            = (*CampaignRepo)(nil)
	_ contracts.CampaignFinder          = (*CampaignRepo)(nil)
	_ campaigncontracts.Repo            = (*CampaignRepo)(nil)
	_ dashboardcontracts.CampaignReader = (*CampaignRepo)(nil)
)

// NewCampaignRepo adopts a live gorm handle (reached through the wrapper's
// embedded DB at the composition root).
func NewCampaignRepo(db *gorm.DB) *CampaignRepo {
	return &CampaignRepo{db: db}
}

// Create inserts a new campaign and writes the minted id + timestamps back.
func (r *CampaignRepo) Create(ctx context.Context, c *domain.Campaign) error {
	p := mappers.CampaignToPersistence(*c)
	if err := r.db.WithContext(ctx).Create(&p).Error; err != nil {
		return err
	}
	*c = mappers.CampaignToDomain(p)
	return nil
}

// SetHasAttachment flips has_attachment on an existing campaign.
func (r *CampaignRepo) SetHasAttachment(ctx context.Context, campaignID string, has bool) error {
	return r.db.WithContext(ctx).
		Model(&pmodels.Campaign{}).
		Where("id = ?", campaignID).
		UpdateColumn("has_attachment", has).Error
}

// AdvanceProgress bumps sent_count by one and transitions the campaign's status.
// It returns justCompleted (true ONLY on the first send that crosses
// sent_count >= total, so the worker emits exactly one terminal SSE event) plus the
// campaign total. A still-queued campaign flips to "sending" on its first send.
//
// This is the worker-side counterpart to Create; like EmailLogRepo.RecordResult it
// is not part of the business-owned port (only the worker needs it) so it lives on
// the concrete adapter. The read-modify-write is non-transactional, matching the
// legacy worker — under concurrent sends two workers can both observe the crossing,
// which at worst publishes the done event twice (the SSE stream closes on the first).
func (r *CampaignRepo) AdvanceProgress(ctx context.Context, campaignID string) (bool, int, error) {
	if err := r.db.WithContext(ctx).
		Model(&pmodels.Campaign{}).
		Where("id = ?", campaignID).
		UpdateColumn("sent_count", gorm.Expr("sent_count + 1")).Error; err != nil {
		return false, 0, err
	}

	var campaign pmodels.Campaign
	if err := r.db.WithContext(ctx).
		Select("id, total, sent_count, status").
		First(&campaign, "id = ?", campaignID).Error; err != nil {
		return false, 0, err
	}

	switch {
	case campaign.SentCount >= campaign.Total && campaign.Status != "done":
		now := time.Now()
		if err := r.db.WithContext(ctx).
			Model(&pmodels.Campaign{}).
			Where("id = ?", campaignID).
			Updates(map[string]interface{}{"status": "done", "completed_at": &now}).Error; err != nil {
			return false, campaign.Total, err
		}
		return true, campaign.Total, nil
	case campaign.Status == "queued":
		if err := r.db.WithContext(ctx).
			Model(&pmodels.Campaign{}).
			Where("id = ?", campaignID).
			UpdateColumn("status", "sending").Error; err != nil {
			return false, campaign.Total, err
		}
	}
	return false, campaign.Total, nil
}

// DeleteCompletedBefore purges campaigns in "done" status whose completed_at is
// older than cutoff, returning how many were removed. Email-log rows are
// deliberately NOT touched — they are the permanent delivery audit trail; only the
// batch metadata is reclaimed by the worker's periodic cleanup.
func (r *CampaignRepo) DeleteCompletedBefore(ctx context.Context, cutoff time.Time) (int64, error) {
	res := r.db.WithContext(ctx).
		Where("status = 'done' AND completed_at < ?", cutoff).
		Delete(&pmodels.Campaign{})
	return res.RowsAffected, res.Error
}

// ─── campaign feature's read port ───────────────────────────────────────────────

// ListForUser returns one page of a user's campaigns (newest queued first) plus
// the total count, mirroring the legacy repository's List verbatim. A user with
// no campaigns yields a nil slice (JSON null), matching the legacy gorm result.
func (r *CampaignRepo) ListForUser(ctx context.Context, userID string, page, limit int) ([]domain.Campaign, int64, error) {
	var rows []pmodels.Campaign
	var total int64
	q := r.db.WithContext(ctx).Model(&pmodels.Campaign{}).Where("user_id = ?", userID)
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := q.Order("queued_at DESC").
		Offset((page - 1) * limit).
		Limit(limit).
		Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	// Map manually (not the batch mapper) so an empty result stays nil — the
	// legacy controller passes the slice straight to the envelope, which renders
	// nil as JSON null.
	var out []domain.Campaign
	for _, p := range rows {
		out = append(out, mappers.CampaignToDomain(p))
	}
	return out, total, nil
}

// FindByID loads one campaign by primary key, mapping a miss to
// contracts.ErrCampaignNotFound so the use-case never sees a GORM error.
func (r *CampaignRepo) FindByID(ctx context.Context, id string) (domain.Campaign, error) {
	var p pmodels.Campaign
	err := r.db.WithContext(ctx).First(&p, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.Campaign{}, campaigncontracts.ErrCampaignNotFound
	}
	if err != nil {
		return domain.Campaign{}, err
	}
	return mappers.CampaignToDomain(p), nil
}

// ─── dashboard feature's read port ───────────────────────────────────────────────

// CountByUser returns how many campaigns a user has run — the dashboard's headline
// campaign tally. A single COUNT, no row materialisation.
func (r *CampaignRepo) CountByUser(ctx context.Context, userID string) (int, error) {
	var n int64
	err := r.db.WithContext(ctx).
		Model(&pmodels.Campaign{}).
		Where("user_id = ?", userID).
		Count(&n).Error
	return int(n), err
}

// TopByDeliverability ranks a user's email campaigns by delivery rate (delivered / sent,
// highest first; delivered count breaks ties) and returns the top `limit`. The INNER JOIN
// to email_logs naturally restricts the ranking to email campaigns — SMS/RCS campaigns
// have no email_logs and so never appear, which is correct because deliverability is an
// email-only concept. Campaigns with nothing actually sent yet are excluded (HAVING sent
// > 0) so an all-queued campaign can't top the chart on a 0/0 rate.
func (r *CampaignRepo) TopByDeliverability(ctx context.Context, userID string, limit int) ([]domain.CampaignDeliverability, error) {
	if limit < 1 {
		limit = 5
	}
	var rows []struct {
		CampaignID string
		Tag        string
		Subject    string
		Channel    string
		Sent       int
		Delivered  int
	}
	const q = `
SELECT c.id AS campaign_id, c.campaign_tag AS tag, c.subject AS subject, c.channel AS channel,
       COUNT(e.id) FILTER (WHERE e.sent_at IS NOT NULL) AS sent,
       COUNT(e.id) FILTER (WHERE e.delivered)           AS delivered
FROM campaigns c
JOIN email_logs e ON e.campaign_id = c.id
WHERE c.user_id = ?
GROUP BY c.id, c.campaign_tag, c.subject, c.channel
HAVING COUNT(e.id) FILTER (WHERE e.sent_at IS NOT NULL) > 0
ORDER BY (COUNT(e.id) FILTER (WHERE e.delivered))::numeric
         / NULLIF(COUNT(e.id) FILTER (WHERE e.sent_at IS NOT NULL), 0) DESC,
         COUNT(e.id) FILTER (WHERE e.delivered) DESC
LIMIT ?`
	if err := r.db.WithContext(ctx).Raw(q, userID, limit).Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]domain.CampaignDeliverability, 0, len(rows))
	for _, x := range rows {
		out = append(out, domain.CampaignDeliverability{
			CampaignID: x.CampaignID,
			Tag:        x.Tag,
			Subject:    x.Subject,
			Channel:    x.Channel,
			Sent:       x.Sent,
			Delivered:  x.Delivered,
		})
	}
	return out, nil
}

// RecentByUser returns a user's most recently created campaigns (newest first), capped at
// `limit` — the dashboard's "recent activity" feed. Ordered by created_at (when the user
// hit send) rather than queued_at so a future-scheduled campaign still sorts by when it
// was made.
func (r *CampaignRepo) RecentByUser(ctx context.Context, userID string, limit int) ([]domain.Campaign, error) {
	if limit < 1 {
		limit = 5
	}
	var rows []pmodels.Campaign
	if err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(limit).
		Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]domain.Campaign, 0, len(rows))
	for _, p := range rows {
		out = append(out, mappers.CampaignToDomain(p))
	}
	return out, nil
}
