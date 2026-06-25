// Package migrations owns the active-runtime schema lifecycle: AutoMigrate over
// the model registry plus the hand-written indexes. It is the hexagonal
// counterpart to the legacy pkg/migrations, but speaks the new persistence
// models in the sibling models package and is driven by the standalone
// runtime/migrator command (the one place DDL is issued). Mirrors the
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
		&models.ConfigAllowedOffice{},
		&models.ConfigDataSource{},
		&models.SmtpCredential{},
		&models.EmailTemplate{},
		&models.Recipient{},
		&models.Campaign{},
		&models.EmailLog{},
		&models.RecentlyContacted{},
		&models.Attachment{},
		&models.AuditLog{},
		// ── Big sweep: multi-channel messaging + mini-CRM ──────────────────────
		// Parents before children: Contact is referenced by Note/Activity/Ticket;
		// Ticket before TicketComment; MessageLog hangs off the existing Campaign.
		&models.Contact{},
		&models.Tag{},
		&models.Segment{},
		&models.Note{},
		&models.Activity{},
		&models.Ticket{},
		&models.TicketComment{},
		&models.MessageLog{},
		// Unified sender directory across email/SMS/RCS (generalises
		// smtp_credentials). No hard FK — credential_id is a soft ref into
		// smtp_credentials — so order is immaterial; kept beside the channel tables.
		&models.Sender{},
		// ── Taxpayer data-source cache (filled by the sync worker) ─────────────
		// Parents before children: the name caches are denormalised into
		// taxpayer_details, but there is no FK — order is immaterial, kept logical.
		&models.CachedState{},
		&models.CachedOffice{},
		&models.TaxpayerDetail{},
		// Suppression ledger consulted before every send — standalone, no FK.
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
		// ── GIN indexes for JSONB columns (fast @> containment + path lookups) ──
		`CREATE INDEX IF NOT EXISTS idx_recipients_params_gin
		    ON recipients USING GIN (params)`,

		`CREATE INDEX IF NOT EXISTS idx_email_templates_tags_gin
		    ON email_templates USING GIN (tags)`,

		// ── Composite indexes for common query patterns ────────────────────────
		`CREATE INDEX IF NOT EXISTS idx_email_logs_user_sent
		    ON email_logs (user_id, sent_at DESC)`,

		`CREATE INDEX IF NOT EXISTS idx_email_logs_campaign_status
		    ON email_logs (campaign_id, status)`,

		`CREATE INDEX IF NOT EXISTS idx_email_logs_from_sent
		    ON email_logs (from_address, sent_at DESC)`,

		// recently_contacted list view: a user's contacts, newest-contact first.
		// (The (user_id, recipient_email) uniqueness is enforced by the composite
		// unique index AutoMigrate builds from the model's struct tags.)
		`CREATE INDEX IF NOT EXISTS idx_recently_contacted_user_last
		    ON recently_contacted (user_id, last_contacted_at DESC)`,

		`CREATE INDEX IF NOT EXISTS idx_recipients_email_lower
		    ON recipients (lower(email))`,

		`CREATE INDEX IF NOT EXISTS idx_recipients_name
		    ON recipients ((params->>'1stparam'))`,

		`CREATE INDEX IF NOT EXISTS idx_recipients_tin
		    ON recipients ((params->>'2ndparam'))`,

		`CREATE INDEX IF NOT EXISTS idx_campaigns_user_status
		    ON campaigns (user_id, status)`,

		`CREATE INDEX IF NOT EXISTS idx_templates_scope_user
		    ON email_templates (scope, user_id)`,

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

		// ── Big sweep: CRM + multi-channel message_logs ───────────────────────
		// Contacts: tag containment (the segment engine's @> matches), owner+status
		// list filter, and case-insensitive name/email/tin lookups.
		`CREATE INDEX IF NOT EXISTS idx_contacts_tags_gin
		    ON contacts USING GIN (tags)`,
		`CREATE INDEX IF NOT EXISTS idx_contacts_owner_status
		    ON contacts (owner_id, status)`,
		`CREATE INDEX IF NOT EXISTS idx_contacts_name_lower
		    ON contacts (lower(full_name))`,
		`CREATE INDEX IF NOT EXISTS idx_contacts_email_lower
		    ON contacts (lower(email))`,

		// Tags catalogue: owner's tags by name.
		`CREATE INDEX IF NOT EXISTS idx_tags_owner_name
		    ON tags (owner_id, name)`,

		// message_logs mirror the email_logs read patterns for the unified view.
		`CREATE INDEX IF NOT EXISTS idx_message_logs_user_sent
		    ON message_logs (user_id, sent_at DESC)`,
		`CREATE INDEX IF NOT EXISTS idx_message_logs_campaign_status
		    ON message_logs (campaign_id, status)`,
		`CREATE INDEX IF NOT EXISTS idx_message_logs_to
		    ON message_logs (to_address)`,

		// Tickets: queue board (status, priority), my-queue (assignee, status), and
		// the SLA-breach sweep over still-open cases.
		`CREATE INDEX IF NOT EXISTS idx_tickets_status_priority
		    ON tickets (status, priority)`,
		`CREATE INDEX IF NOT EXISTS idx_tickets_assignee_status
		    ON tickets (assigned_to, status)`,
		`CREATE INDEX IF NOT EXISTS idx_tickets_sla_open
		    ON tickets (sla_due) WHERE status NOT IN ('RESOLVED', 'CLOSED')`,

		// Timelines: a contact's / ticket's events newest-first.
		`CREATE INDEX IF NOT EXISTS idx_activities_contact_time
		    ON activities (contact_id, occurred_at DESC)`,
		`CREATE INDEX IF NOT EXISTS idx_activities_ticket_time
		    ON activities (ticket_id, occurred_at DESC)`,

		// Contact notes: pinned-first, newest-first per contact.
		`CREATE INDEX IF NOT EXISTS idx_notes_contact
		    ON contact_notes (contact_id, pinned DESC, created_at DESC)`,

		// Channel-scoped template lists (email view stays byte-stable).
		`CREATE INDEX IF NOT EXISTS idx_templates_channel_scope
		    ON email_templates (channel, scope, user_id)`,

		// ── Taxpayer cache: the audience-builder filters (office multi-select,
		// state, TIN, case-insensitive name/email lookups). The composite
		// (office_id, state_id) covers the common "all taxpayers in these offices"
		// and "this state" recipient filters.
		`CREATE INDEX IF NOT EXISTS idx_taxpayers_office_state
		    ON taxpayer_details (office_id, state_id)`,
		`CREATE INDEX IF NOT EXISTS idx_taxpayers_tin_lower
		    ON taxpayer_details (lower(tin))`,
		`CREATE INDEX IF NOT EXISTS idx_taxpayers_email_lower
		    ON taxpayer_details (lower(email))`,
		`CREATE INDEX IF NOT EXISTS idx_taxpayers_name_lower
		    ON taxpayer_details (lower(name))`,

		// ── Coverage scope: office_id read indexes on the denormalised view tables.
		// Each carries office_id as the LEADING column so the office/region/national
		// scope ("office_id IN (...)") is index-served — and, paired with the view's
		// sort column, the list page is read straight off the index. These sit
		// alongside the existing user_id-scoped indexes (the "just mine" filters).
		`CREATE INDEX IF NOT EXISTS idx_email_logs_office_sent
		    ON email_logs (office_id, sent_at DESC)`,
		`CREATE INDEX IF NOT EXISTS idx_message_logs_office_sent
		    ON message_logs (office_id, sent_at DESC)`,
		`CREATE INDEX IF NOT EXISTS idx_recently_contacted_office_last
		    ON recently_contacted (office_id, last_contacted_at DESC)`,
		`CREATE INDEX IF NOT EXISTS idx_campaigns_office_status
		    ON campaigns (office_id, status)`,
		`CREATE INDEX IF NOT EXISTS idx_smtp_office_default
		    ON smtp_credentials (office_id, is_default DESC, sent_count DESC)`,

		// senders directory: the scoped, channel-filtered picker list — office scope
		// (leading) + channel selector. (channel, provider, address) uniqueness is
		// enforced by the composite unique index AutoMigrate builds from the tags.
		`CREATE INDEX IF NOT EXISTS idx_senders_office_channel
		    ON senders (office_id, channel, is_default DESC, sent_count DESC)`,

		// ── Email deliverability ledger: the FE page is searched by EITHER the
		// email address OR the recipient id (taxpayer / staff / consultant — all
		// strings), so both get a case-insensitive functional index. The primary
		// key already covers the worker's exact-match gate read.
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
