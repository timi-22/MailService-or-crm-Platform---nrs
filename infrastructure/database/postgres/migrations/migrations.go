// Package migrations owns the active-runtime schema lifecycle: AutoMigrate over
// the model registry plus the hand-written indexes. It is the hexagonal
// counterpart to the legacy pkg/migrations, but speaks the new persistence
// models in the sibling models package and is applied on boot by Run() — the one
// place DDL is issued. Mirrors the
// report-service / socialmediabucket convention of a single explicit,
// reviewable model list rather than reflection or per-package registration.
package migrations

import (
	"fmt"

	"email-service-app/infrastructure/database/postgres/models"

	"gorm.io/gorm"
)

// Registry is every persistence model in safe AutoMigrate order (parents before
// children). Adding a table = adding its model here — no reflection, no
// per-package side-effect registration, so the full schema is auditable in one
// place. RecipientValidation from the legacy schema is deliberately absent:
// per-address deliverability is now tracked by email_deliverability (the
// send-time suppression ledger), so there is no pre-send DNS validation table.
func Registry() []interface{} {
	return []interface{}{
		&models.User{},
		&models.SmtpCredential{},
		&models.Campaign{},
		&models.EmailLog{},
		&models.Attachment{},
		&models.AuditLog{},
		// MessageLog hangs off the existing Campaign (SMS/RCS sibling of EmailLog).
		&models.MessageLog{},
		// Unified sender directory across email/SMS/RCS (generalises
		// smtp_credentials). No hard FK — credential_id is a soft ref into
		// smtp_credentials — so order is immaterial; kept beside the channel tables.
		&models.Sender{},
		// Suppression ledger consulted before every email send — standalone, no FK.
		&models.EmailDeliverability{},
	}
}

// Auto runs AutoMigrate over the registry and then creates the hand-written
// indexes. It is idempotent: AutoMigrate only adds missing tables/columns and
// every index statement uses IF NOT EXISTS, so it is safe on every boot.
func Auto(db *gorm.DB) error {
	if err := db.AutoMigrate(Registry()...); err != nil {
		return fmt.Errorf("automigrate: %w", err)
	}
	if err := createIndexes(db); err != nil {
		return fmt.Errorf("create indexes: %w", err)
	}
	return nil
}

// createIndexes installs the GIN / composite / partial indexes that AutoMigrate
// cannot express via struct tags. Every statement is IF NOT EXISTS so reruns are
// no-ops. (The legacy recipient_validations index is intentionally dropped — that
// table no longer exists in the hexagonal schema.)
func createIndexes(db *gorm.DB) error {
	stmts := []string{
		// ── Composite indexes for common query patterns ────────────────────────
		`CREATE INDEX IF NOT EXISTS idx_email_logs_user_sent
		    ON email_logs (user_id, sent_at DESC)`,

		`CREATE INDEX IF NOT EXISTS idx_email_logs_campaign_status
		    ON email_logs (campaign_id, status)`,

		`CREATE INDEX IF NOT EXISTS idx_email_logs_from_sent
		    ON email_logs (from_address, sent_at DESC)`,

		`CREATE INDEX IF NOT EXISTS idx_campaigns_user_status
		    ON campaigns (user_id, status)`,

		`CREATE INDEX IF NOT EXISTS idx_smtp_user_address
		    ON smtp_credentials (user_id, address)`,

		// ── Partial indexes for hot paths ─────────────────────────────────────
		`CREATE INDEX IF NOT EXISTS idx_campaigns_active
		    ON campaigns (status) WHERE status IN ('queued', 'sending')`,

		`CREATE INDEX IF NOT EXISTS idx_email_logs_bounced
		    ON email_logs (to_address) WHERE bounced = true`,

		`CREATE INDEX IF NOT EXISTS idx_email_logs_failed
		    ON email_logs (campaign_id) WHERE failed = true`,

		`CREATE INDEX IF NOT EXISTS idx_users_active
		    ON users (email) WHERE deleted_account = false`,

		// message_logs mirror the email_logs read patterns for the unified view.
		`CREATE INDEX IF NOT EXISTS idx_message_logs_user_sent
		    ON message_logs (user_id, sent_at DESC)`,
		`CREATE INDEX IF NOT EXISTS idx_message_logs_campaign_status
		    ON message_logs (campaign_id, status)`,
		`CREATE INDEX IF NOT EXISTS idx_message_logs_to
		    ON message_logs (to_address)`,

		// senders directory: the channel-filtered picker list. (channel, provider,
		// address) uniqueness is enforced by the composite unique index AutoMigrate
		// builds from the tags.
		`CREATE INDEX IF NOT EXISTS idx_senders_channel
		    ON senders (channel, is_default DESC, sent_count DESC)`,

		// ── Email deliverability ledger: the FE page is searched by EITHER the
		// email address OR the recipient id, so both get a case-insensitive
		// functional index. The primary key covers the worker's exact-match gate read.
		`CREATE INDEX IF NOT EXISTS idx_deliverability_email_lower
		    ON email_deliverability (lower(email_address))`,
		`CREATE INDEX IF NOT EXISTS idx_deliverability_recipient_lower
		    ON email_deliverability (lower(recipient_id))`,
	}

	for _, s := range stmts {
		if err := db.Exec(s).Error; err != nil {
			return fmt.Errorf("index error: %w\nSQL: %s", err, s)
		}
	}
	return nil
}
