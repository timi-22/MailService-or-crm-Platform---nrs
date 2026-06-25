package repositories

import (
	"context"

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
// port (List, behind the office-scoped channel picker) and the smtpcredential
// feature's SenderDirectory write port (Mirror, the credential-create → directory
// sync). No feature imports another; one adapter serves both.
type SendersRepo struct {
	db *gorm.DB
}

// Compile-time proof the adapter satisfies both business-owned ports it backs.
var (
	_ senderscontracts.Repo         = (*SendersRepo)(nil)
	_ smtpcontracts.SenderDirectory = (*SendersRepo)(nil)
)

// NewSendersRepo adopts a live gorm handle.
func NewSendersRepo(db *gorm.DB) *SendersRepo { return &SendersRepo{db: db} }

// List returns the directory rows within the query's office scope, filtered by
// the optional channel/provider, ordered default-first then most-used.
// applyOfficeScope serves the coverage boundary (NATIONAL → all; OFFICE/REGIONAL
// → office_id IN (…); none → no rows); the
// (office_id, channel, is_default DESC, sent_count DESC) index backs the common
// channel-filtered picker page.
func (r *SendersRepo) List(ctx context.Context, q senderscontracts.Query) ([]domain.Sender, error) {
	db := applyOfficeScope(r.db.WithContext(ctx).Model(&pmodels.Sender{}), q.Scope, "office_id")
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
