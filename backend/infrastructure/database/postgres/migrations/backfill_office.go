package migrations

import (
	"fmt"

	domain "email-service-app/business/_cores/models"
	"email-service-app/infrastructure/database/postgres/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// BackfillOfficeScope is a ONE-OFF, idempotent data backfill for the coverage-scope
// rollout. It (a) stamps office_id onto the pre-existing view rows from each row's
// owning user (users.office_id), and (b) seeds the unified senders directory from
// the legacy smtp_credentials table. New writes stamp office_id themselves and the
// credential-create path mirrors each credential into senders, so this exists ONLY
// to lift EXISTING databases onto the new schema.
//
// Pseudo-migration convention (see MEMORY): run it once per environment via the
// migrator, then DELETE this file and its call in runtime/migrator/main.go. It is
// safe to leave in for a while — every statement is guarded (office_id = 0 only;
// NOT-EXISTS for senders) so reruns are no-ops — but it is not steady-state schema.
func BackfillOfficeScope(db *gorm.DB) error {
	// (a) office_id ← users.office_id, only for rows still at the default 0 whose
	// owning user has a known (non-zero) office. Each table is its own idempotent
	// UPDATE … FROM (portable Postgres correlated update).
	for _, table := range []string{
		"email_logs",
		"message_logs",
		"campaigns",
		"recently_contacted",
		"smtp_credentials",
	} {
		sql := fmt.Sprintf(`
			UPDATE %s AS t
			SET office_id = u.office_id
			FROM users AS u
			WHERE t.user_id = u.id
			  AND t.office_id = 0
			  AND u.office_id <> 0`, table)
		if err := db.Exec(sql).Error; err != nil {
			return fmt.Errorf("backfill office_id on %s: %w", table, err)
		}
	}

	// (b) Seed senders from smtp_credentials: one (email, smtp) directory row per
	// credential, referencing the credential for its secret. Done in Go (uuid.New,
	// like Seed) for portability; the per-row NOT-EXISTS check keeps it idempotent
	// and respects the (channel, provider, address) uniqueness.
	var creds []models.SmtpCredential
	if err := db.Find(&creds).Error; err != nil {
		return fmt.Errorf("load smtp_credentials for sender seed: %w", err)
	}
	for _, cr := range creds {
		var n int64
		if err := db.Model(&models.Sender{}).
			Where("channel = ? AND provider = ? AND address = ?",
				domain.ChannelEmail.String(), domain.ProviderSMTP.String(), cr.Address).
			Count(&n).Error; err != nil {
			return fmt.Errorf("check existing sender %s: %w", cr.Address, err)
		}
		if n > 0 {
			continue
		}
		row := models.Sender{
			BaseModel:    models.BaseModel{ID: uuid.New().String(), CreatedAt: cr.CreatedAt, UpdatedAt: cr.UpdatedAt},
			UserID:       cr.UserID,
			OfficeID:     cr.OfficeID,
			Channel:      domain.ChannelEmail.String(),
			Provider:     domain.ProviderSMTP.String(),
			Address:      cr.Address,
			DisplayName:  cr.SenderName,
			ReplyTo:      cr.ReplyTo,
			CredentialID: cr.ID,
			IsDefault:    cr.IsDefault,
			Status:       domain.SenderActive,
			SentCount:    cr.SentCount,
		}
		if err := db.Create(&row).Error; err != nil {
			return fmt.Errorf("seed sender from credential %s: %w", cr.Address, err)
		}
	}

	return nil
}
