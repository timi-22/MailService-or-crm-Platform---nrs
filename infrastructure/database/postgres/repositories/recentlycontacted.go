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
// recentlycontacted feature's read port (List, behind the office-scoped list view).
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

// Touch upserts the GLOBAL (recipient, TIN) aggregate: it inserts a fresh row with
// sent_count 1, or — on the (recipient_email, recipient_tax_id) unique conflict —
// increments sent_count and bumps last_contacted_at. The key is global (not
// per-user): a second officer contacting the same recipient bumps the same row, so
// sent_count is the service-wide tally and the office-scoped list view sees one row
// per recipient. TIN is part of the key, so the same email under a different TIN
// inserts a separate row rather than bumping this one; an empty taxID ("") is a
// first-class key value (the TIN-less bucket). user_id and office_id are refreshed
// to the latest toucher ("last contacted by / from"): office_id never clears back
// to 0 on a later office-less touch (COALESCE over NULLIF(…,0)); user_id is always
// non-empty here (blank-user touches return early). A blank user or recipient is
// ignored. Best-effort by contract: callers treat a returned error as non-fatal.
func (r *RecentlyContactedRepo) Touch(ctx context.Context, userID string, officeID int, recipientEmail string, taxID string) error {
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
			Columns: []clause.Column{{Name: "recipient_email"}, {Name: "recipient_tax_id"}},
			DoUpdates: clause.Assignments(map[string]interface{}{
				"last_contacted_at": now,
				"sent_count":        gorm.Expr("recently_contacted.sent_count + 1"),
				"user_id":           gorm.Expr("EXCLUDED.user_id"),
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
