package repositories

import (
	"context"
	"errors"
	"strings"
	"time"

	domain "email-service-app/business/_cores/models"
	deliverabilitycontracts "email-service-app/business/deliverability/_shared/contracts"
	"email-service-app/infrastructure/database/postgres/mappers"
	pmodels "email-service-app/infrastructure/database/postgres/models"

	"gorm.io/gorm"
)

// EmailDeliverabilityRepo is the suppression-ledger gateway: a point read the worker
// runs before every send (Get) and the single-statement upsert it runs after a
// failed send (RecordFailure). Both sides normalise the email the same way so the
// primary key never forks on case / whitespace.
type EmailDeliverabilityRepo struct {
	db *gorm.DB
}

// NewEmailDeliverabilityRepo adopts the local Postgres handle.
func NewEmailDeliverabilityRepo(db *gorm.DB) *EmailDeliverabilityRepo {
	return &EmailDeliverabilityRepo{db: db}
}

// Compile-time proof that this same repo also satisfies the Email Deliverability page's
// read port (business/deliverability/_shared/contracts.Reader) — the worker writes the
// ledger through Get/RecordFailure and the admin page reads it back through List, with
// neither feature importing the other. The admin delete reuses the same repo through the
// sibling Remover port.
var (
	_ deliverabilitycontracts.Reader  = (*EmailDeliverabilityRepo)(nil)
	_ deliverabilitycontracts.Remover = (*EmailDeliverabilityRepo)(nil)
)

// normalizeEmail is the one canonical form (trimmed + lower-cased) shared by the
// gate read and the failure upsert so they always address the same row.
func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// Get returns the ledger row for an address. found is false (with a nil error) when
// the address has never failed — the caller treats that as "deliverable, send it".
func (r *EmailDeliverabilityRepo) Get(ctx context.Context, email string) (pmodels.EmailDeliverability, bool, error) {
	var row pmodels.EmailDeliverability
	err := r.db.WithContext(ctx).
		Where("email_address = ?", normalizeEmail(email)).
		First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return pmodels.EmailDeliverability{}, false, nil
	}
	if err != nil {
		return pmodels.EmailDeliverability{}, false, err
	}
	return row, true, nil
}

// RecordFailure upserts a fresh delivery failure: it inserts the row at count 1 or,
// when the address is already known, increments failure_count and refreshes the
// reason / timestamp. recipient_id / recipient_type only overwrite the stored value
// when the new one is non-empty (COALESCE(NULLIF(…))), so a later failure that
// happens to lack the id never blanks out who the address belonged to.
func (r *EmailDeliverabilityRepo) RecordFailure(ctx context.Context, email, recipientID, recipientType, reason string) error {
	now := time.Now()
	const q = `
INSERT INTO email_deliverability
    (email_address, recipient_id, recipient_type, failure_count, last_reason, last_failed_at, created_at, updated_at)
VALUES (?, ?, ?, 1, ?, ?, ?, ?)
ON CONFLICT (email_address) DO UPDATE SET
    failure_count  = email_deliverability.failure_count + 1,
    recipient_id   = COALESCE(NULLIF(EXCLUDED.recipient_id, ''),   email_deliverability.recipient_id),
    recipient_type = COALESCE(NULLIF(EXCLUDED.recipient_type, ''), email_deliverability.recipient_type),
    last_reason    = EXCLUDED.last_reason,
    last_failed_at = EXCLUDED.last_failed_at,
    updated_at     = EXCLUDED.updated_at`
	return r.db.WithContext(ctx).
		Exec(q, normalizeEmail(email), recipientID, recipientType, reason, now, now, now).Error
}

// List returns one page of the suppression ledger (newest failure first) plus the total
// match count, for the Email Deliverability admin page. An empty search returns the whole
// ledger; a non-empty search matches the email address OR the recipient id as a
// case-insensitive substring — the page is searchable by either, and every id space is
// strings. The ledger has no office column, so there is no coverage scope here. page is
// 1-based; both page and limit are defended here so a direct caller can't underflow the
// OFFSET.
func (r *EmailDeliverabilityRepo) List(ctx context.Context, search string, page, limit int) ([]domain.DeliverabilityEntry, int64, error) {
	q := r.db.WithContext(ctx).Model(&pmodels.EmailDeliverability{})
	if s := strings.TrimSpace(search); s != "" {
		like := "%" + strings.ToLower(s) + "%"
		q = q.Where("LOWER(email_address) LIKE ? OR LOWER(recipient_id) LIKE ?", like, like)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 50
	}

	var rows []pmodels.EmailDeliverability
	if err := q.Order("last_failed_at DESC").
		Offset((page - 1) * limit).
		Limit(limit).
		Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	return mappers.DeliverabilitiesToDomain(rows), total, nil
}

// Delete hard-removes one ledger row by address for the admin's "delete address" action.
// The address is normalised to the same canonical form the gate and the failure upsert
// use, so it matches the stored key regardless of caller casing. A delete that hits no
// row returns ErrEntryNotFound so the page can distinguish an already-gone address from a
// real failure; the worker re-creates the row on the address's next failure if it bounces
// again.
func (r *EmailDeliverabilityRepo) Delete(ctx context.Context, email string) error {
	res := r.db.WithContext(ctx).
		Where("email_address = ?", normalizeEmail(email)).
		Delete(&pmodels.EmailDeliverability{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return deliverabilitycontracts.ErrEntryNotFound
	}
	return nil
}
