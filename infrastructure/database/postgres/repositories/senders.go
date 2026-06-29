package repositories

import (
	"context"
	"errors"
	"strings"

	domain "email-service-app/business/_cores/models"
	senderscontracts "email-service-app/business/senders/_shared/contracts"
	smtpcontracts "email-service-app/business/smtpcredential/_shared/contracts"
	"email-service-app/infrastructure/database/postgres/mappers"
	pmodels "email-service-app/infrastructure/database/postgres/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// SendersRepo is the GORM-backed adapter for the unified senders directory. It
// satisfies two business-owned ports from one type: the senders feature's read
// port (List, behind the channel picker) and the smtpcredential feature's
// SenderDirectory write port (Mirror, the credential-create → directory sync). No
// feature imports another; one adapter serves both.
type SendersRepo struct {
	db *gorm.DB
}

// Compile-time proof the adapter satisfies every business-owned port it backs:
// the senders read port (List), its admin write port (Manager: Get/Add/SetDefault/
// Delete), and the smtpcredential feature's SenderDirectory (Mirror). No feature
// imports another; one adapter serves all three.
var (
	_ senderscontracts.Repo         = (*SendersRepo)(nil)
	_ senderscontracts.Manager      = (*SendersRepo)(nil)
	_ smtpcontracts.SenderDirectory = (*SendersRepo)(nil)
)

// NewSendersRepo adopts a live gorm handle.
func NewSendersRepo(db *gorm.DB) *SendersRepo { return &SendersRepo{db: db} }

// List returns the directory rows, filtered by the optional channel/provider,
// ordered default-first then most-used. The (channel, is_default DESC,
// sent_count DESC) index backs the common channel-filtered picker page.
func (r *SendersRepo) List(ctx context.Context, q senderscontracts.Query) ([]domain.Sender, error) {
	db := r.db.WithContext(ctx).Model(&pmodels.Sender{})
	if q.Channel != "" {
		db = db.Where("channel = ?", q.Channel)
	}
	if q.Provider != "" {
		db = db.Where("provider = ?", q.Provider)
	}
	var rows []pmodels.Sender
	if err := db.Order("is_default DESC, sent_count DESC").Find(&rows).Error; err != nil {
		return nil, err
	}
	return mappers.SendersToDomain(rows), nil
}

// DefaultEmailSender returns the email sender a dispatch falls back to when it
// names none: the default active email row, or — when none is flagged default —
// the most-used active one. The directory is a single shared pool, so this is a
// global pick with no office scoping. A miss maps onto ErrSenderNotFound.
func (r *SendersRepo) DefaultEmailSender(ctx context.Context) (domain.Sender, error) {
	var p pmodels.Sender
	err := r.db.WithContext(ctx).
		Where("channel = ? AND status = ?", string(domain.ChannelEmail), domain.SenderActive).
		Order("is_default DESC, sent_count DESC").
		First(&p).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.Sender{}, senderscontracts.ErrSenderNotFound
	}
	if err != nil {
		return domain.Sender{}, err
	}
	return mappers.SenderToDomain(p), nil
}

// Mirror idempotently inserts a directory row for a sender identity, leaving any
// existing row on the (channel, provider, address) unique key untouched (ON
// CONFLICT DO NOTHING). The BaseModel hook mints the id; a discarded mint on
// conflict is harmless. Used by the credential-create path to keep the picker in
// lock-step with smtp_credentials.
func (r *SendersRepo) Mirror(ctx context.Context, s domain.Sender) error {
	if s.Address == "" {
		return nil
	}
	p := mappers.SenderToPersistence(s)
	return r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "channel"}, {Name: "provider"}, {Name: "address"}},
			DoNothing: true,
		}).
		Create(&p).Error
}

// ─── senders feature's Manager (admin write) port ───────────────────────────────

// Get loads one directory row by id, mapping gorm.ErrRecordNotFound onto the
// boundary ErrSenderNotFound so the use-case never sees a GORM type.
func (r *SendersRepo) Get(ctx context.Context, senderID string) (domain.Sender, error) {
	var p pmodels.Sender
	err := r.db.WithContext(ctx).First(&p, "id = ?", senderID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.Sender{}, senderscontracts.ErrSenderNotFound
	}
	if err != nil {
		return domain.Sender{}, err
	}
	return mappers.SenderToDomain(p), nil
}

// Add inserts a new directory row and writes the minted id/timestamps back. A
// clash on the (channel, provider, address) unique key maps onto ErrDuplicateSender.
func (r *SendersRepo) Add(ctx context.Context, s domain.Sender) (domain.Sender, error) {
	p := mappers.SenderToPersistence(s)
	if err := r.db.WithContext(ctx).Create(&p).Error; err != nil {
		msg := strings.ToLower(err.Error())
		if strings.Contains(msg, "unique") || strings.Contains(msg, "duplicate") {
			return domain.Sender{}, senderscontracts.ErrDuplicateSender
		}
		return domain.Sender{}, err
	}
	return mappers.SenderToDomain(p), nil
}

// SetDefault promotes senderID to the directory's single default — clearing every
// other row first — and, when replyTo is non-empty, updates its reply-to. Any
// linked SMTP credential is kept in lock-step (one default per user). The whole
// flip runs in one transaction; a miss returns ErrSenderNotFound.
func (r *SendersRepo) SetDefault(ctx context.Context, senderID, replyTo string) (domain.Sender, error) {
	var out pmodels.Sender
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var target pmodels.Sender
		if err := tx.First(&target, "id = ?", senderID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return senderscontracts.ErrSenderNotFound
			}
			return err
		}

		if err := tx.Model(&pmodels.Sender{}).
			Where("id <> ?", target.ID).
			UpdateColumn("is_default", false).Error; err != nil {
			return err
		}

		updates := map[string]any{"is_default": true}
		if replyTo != "" {
			updates["reply_to"] = replyTo
		}
		if err := tx.Model(&pmodels.Sender{}).
			Where("id = ?", target.ID).
			Updates(updates).Error; err != nil {
			return err
		}

		if target.CredentialID != "" {
			if err := tx.Model(&pmodels.SmtpCredential{}).
				Where("user_id = ?", target.UserID).
				UpdateColumn("is_default", false).Error; err != nil {
				return err
			}
			credUpdates := map[string]any{"is_default": true}
			if replyTo != "" {
				credUpdates["reply_to"] = replyTo
			}
			if err := tx.Model(&pmodels.SmtpCredential{}).
				Where("id = ?", target.CredentialID).
				Updates(credUpdates).Error; err != nil {
				return err
			}
		}

		return tx.First(&out, "id = ?", target.ID).Error
	})
	if err != nil {
		return domain.Sender{}, err
	}
	return mappers.SenderToDomain(out), nil
}

// Delete hard-removes the directory row and, when present, its linked SMTP
// credential — both in one transaction (the BaseModel carries no soft-delete, so
// the unique identity frees immediately for re-add). A miss returns ErrSenderNotFound.
func (r *SendersRepo) Delete(ctx context.Context, senderID string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var target pmodels.Sender
		if err := tx.First(&target, "id = ?", senderID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return senderscontracts.ErrSenderNotFound
			}
			return err
		}
		if err := tx.Delete(&pmodels.Sender{}, "id = ?", target.ID).Error; err != nil {
			return err
		}
		if target.CredentialID != "" {
			if err := tx.Delete(&pmodels.SmtpCredential{}, "id = ?", target.CredentialID).Error; err != nil {
				return err
			}
		}
		return nil
	})
}
