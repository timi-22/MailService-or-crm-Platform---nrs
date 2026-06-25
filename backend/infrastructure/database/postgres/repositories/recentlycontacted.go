package repositories

import (
	"context"
	"time"

	domain "email-service-app/business/_cores/models"
	rccontracts "email-service-app/business/recentlycontacted/_shared/contracts"
	sendcontracts "email-service-app/business/send/_shared/contracts"
	"email-service-app/infrastructure/database/postgres/mappers"
	pmodels "email-service-app/infrastructure/database/postgres/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// RecentlyContactedRepo is the GORM-backed adapter for the recently_contacted
// aggregate. It satisfies two business-owned ports from one type: the send
// feature's write port (Touch, called per recipient by the dispatch path) and the
// recentlycontacted feature's read port (ListByUser, behind the list view).
type RecentlyContactedRepo struct {
	db *gorm.DB
}

// Compile-time proof the adapter satisfies both business-owned ports.
var (
	_ sendcontracts.RecentlyContactedRepo = (*RecentlyContactedRepo)(nil)
	_ rccontracts.RecentlyContactedRepo   = (*RecentlyContactedRepo)(nil)
)

// NewRecentlyContactedRepo adopts a live gorm handle.
func NewRecentlyContactedRepo(db *gorm.DB) *RecentlyContactedRepo {
	return &RecentlyContactedRepo{db: db}
}

// Touch upserts the (user, recipient) aggregate: it inserts a fresh row with
// sent_count 1, or — on the (user_id, recipient_email) unique conflict —
// increments sent_count and bumps last_contacted_at. A previously-known TIN is
// preserved when a later touch carries none (COALESCE(existing, incoming)); the
// denormalised office_id is likewise refreshed from the touching actor but never
// cleared back to 0 by a later office-less touch (COALESCE over NULLIF(…,0)). A
// blank user or recipient is ignored. Best-effort by contract: callers treat a
// returned error as non-fatal.
func (r *RecentlyContactedRepo) Touch(ctx context.Context, userID string, officeID int, recipientEmail string, taxID *string) error {
	if userID == "" || recipientEmail == "" {
		return nil
	}
	now := time.Now().UTC()
	row := pmodels.RecentlyContacted{
		UserID:          userID,
		OfficeID:        officeID,
		RecipientEmail:  recipientEmail,
		RecipientTaxID:  taxID,
		LastContactedAt: now,
		SentCount:       1,
	}
	return r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "user_id"}, {Name: "recipient_email"}},
			DoUpdates: clause.Assignments(map[string]interface{}{
				"last_contacted_at": now,
				"sent_count":        gorm.Expr("recently_contacted.sent_count + 1"),
				"recipient_tax_id":  gorm.Expr("COALESCE(recently_contacted.recipient_tax_id, EXCLUDED.recipient_tax_id)"),
				"office_id":         gorm.Expr("COALESCE(NULLIF(EXCLUDED.office_id, 0), recently_contacted.office_id)"),
				"updated_at":        now,
			}),
		}).
		Create(&row).Error
}

// List returns the recently-contacted rows within the query's office scope,
// most-recent contact first, with a clamped page size. applyOfficeScope serves
// the coverage boundary (NATIONAL → all; OFFICE/REGIONAL → office_id IN (…);
// none → no rows); the (office_id, last_contacted_at DESC) index backs the page.
func (r *RecentlyContactedRepo) List(ctx context.Context, q rccontracts.RecentlyContactedQuery) ([]domain.RecentlyContacted, error) {
	limit := q.Limit
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	offset := q.Offset
	if offset < 0 {
		offset = 0
	}

	var rows []pmodels.RecentlyContacted
	if err := applyOfficeScope(r.db.WithContext(ctx), q.Scope, "office_id").
		Order("last_contacted_at DESC").
		Limit(limit).Offset(offset).
		Find(&rows).Error; err != nil {
		return nil, err
	}
	return mappers.RecentlyContactedListToDomain(rows), nil
}
