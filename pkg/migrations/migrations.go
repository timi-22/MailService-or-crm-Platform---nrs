// pkg/migrations/migrations.go
package migrations

import (
	"fmt"
	"log"

	"email-service-app/models"

	"gorm.io/gorm"
)

// AllModels returns every model in safe migration order.
func AllModels() []interface{} {
	return []interface{}{
		&models.User{},
		&models.SmtpCredential{},
		&models.EmailTemplate{},
		&models.Recipient{},
		&models.RecipientValidation{},
		&models.Campaign{},
		&models.EmailLog{},
		&models.Attachment{},
	}
}

// RunMigrations auto-migrates all tables then creates custom indexes.
func RunMigrations(db *gorm.DB) {
	if err := db.AutoMigrate(AllModels()...); err != nil {
		log.Fatalf("[migrations] AutoMigrate failed: %v", err)
	}
	fmt.Printf("[migrations] migrated %d tables\n", len(AllModels()))

	if err := createIndexes(db); err != nil {
		log.Printf("[migrations] index warning: %v", err)
	}
}

func createIndexes(db *gorm.DB) error {
	stmts := []string{
		// ── GIN indexes for JSONB columns ─────────────────────────────────────
		// Enables fast @> containment queries and full JSONB path lookups.
		`CREATE INDEX IF NOT EXISTS idx_recipients_params_gin
		    ON recipients USING GIN (params)`,

		`CREATE INDEX IF NOT EXISTS idx_email_templates_tags_gin
		    ON email_templates USING GIN (tags)`,

		// ── Composite indexes for common query patterns ────────────────────────
		// Email log queries: user's logs ordered by time
		`CREATE INDEX IF NOT EXISTS idx_email_logs_user_sent
		    ON email_logs (user_id, sent_at DESC)`,

		// Email log queries: campaign breakdown
		`CREATE INDEX IF NOT EXISTS idx_email_logs_campaign_status
		    ON email_logs (campaign_id, status)`,

		// Email log queries: past-emails page filters
		`CREATE INDEX IF NOT EXISTS idx_email_logs_from_sent
		    ON email_logs (from_address, sent_at DESC)`,

		// Recipient search by email prefix
		`CREATE INDEX IF NOT EXISTS idx_recipients_email_lower
		    ON recipients (lower(email))`,

		// Recipient name search (1stparam) — expression index on JSONB field
		`CREATE INDEX IF NOT EXISTS idx_recipients_name
		    ON recipients ((params->>'1stparam'))`,

		// Recipient TIN search (2ndparam)
		`CREATE INDEX IF NOT EXISTS idx_recipients_tin
		    ON recipients ((params->>'2ndparam'))`,

		// Campaign lookup by user + status
		`CREATE INDEX IF NOT EXISTS idx_campaigns_user_status
		    ON campaigns (user_id, status)`,

		// Template scope filter
		`CREATE INDEX IF NOT EXISTS idx_templates_scope_user
		    ON email_templates (scope, user_id)`,

		// Sender address lookup per user
		`CREATE INDEX IF NOT EXISTS idx_smtp_user_address
		    ON smtp_credentials (user_id, address)`,

		// Validation lookups
		`CREATE INDEX IF NOT EXISTS idx_validations_email_valid
		    ON recipient_validations (email, is_valid)`,

		// ── Partial indexes for hot paths ─────────────────────────────────────
		`CREATE INDEX IF NOT EXISTS idx_campaigns_active
		    ON campaigns (status) WHERE status IN ('queued', 'sending')`,

		`CREATE INDEX IF NOT EXISTS idx_email_logs_bounced
		    ON email_logs (to_address) WHERE bounced = true`,

		`CREATE INDEX IF NOT EXISTS idx_email_logs_failed
		    ON email_logs (campaign_id) WHERE failed = true`,

		`CREATE INDEX IF NOT EXISTS idx_users_active
		    ON users (email) WHERE deleted_account = false`,
	}

	for _, s := range stmts {
		if err := db.Exec(s).Error; err != nil {
			return fmt.Errorf("index error: %w\nSQL: %s", err, s)
		}
	}
	fmt.Println("[migrations] all indexes created")
	return nil
}
