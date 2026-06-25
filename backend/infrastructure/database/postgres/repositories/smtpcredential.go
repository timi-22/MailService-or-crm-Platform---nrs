package repositories

import (
	"context"
	"errors"

	domain "email-service-app/business/_cores/models"
	dashboardcontracts "email-service-app/business/dashboard/_shared/contracts"
	sendcontracts "email-service-app/business/send/_shared/contracts"
	"email-service-app/business/smtpcredential/_shared/contracts"
	"email-service-app/infrastructure/database/postgres/mappers"
	pmodels "email-service-app/infrastructure/database/postgres/models"

	"gorm.io/gorm"
)

// SmtpCredentialRepo is the GORM-backed adapter for the smtpcredential feature's
// persistence port. It speaks the domain model on its surface and maps
// gorm.ErrRecordNotFound onto contracts.ErrCredentialNotFound so the use-cases
// never see a GORM type.
type SmtpCredentialRepo struct {
	db *gorm.DB
}

// Compile-time proof the adapter satisfies every business-owned port it backs:
// the smtpcredential feature's Repo, the send feature's SenderRepo, and the
// dashboard feature's SenderReader (top-senders widget). No feature imports
// another; one adapter serves all three.
var (
	_ contracts.Repo                  = (*SmtpCredentialRepo)(nil)
	_ sendcontracts.SenderRepo        = (*SmtpCredentialRepo)(nil)
	_ dashboardcontracts.SenderReader = (*SmtpCredentialRepo)(nil)
)

// NewSmtpCredentialRepo adopts a live gorm handle (reached through the wrapper's
// embedded DB at the composition root).
func NewSmtpCredentialRepo(db *gorm.DB) *SmtpCredentialRepo {
	return &SmtpCredentialRepo{db: db}
}

// FindByID loads one credential by primary key.
func (r *SmtpCredentialRepo) FindByID(ctx context.Context, id string) (domain.SmtpCredential, error) {
	var p pmodels.SmtpCredential
	err := r.db.WithContext(ctx).First(&p, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.SmtpCredential{}, contracts.ErrCredentialNotFound
	}
	if err != nil {
		return domain.SmtpCredential{}, err
	}
	return mappers.SmtpCredentialToDomain(p), nil
}

// Create inserts a new credential and writes the minted id + timestamps back.
func (r *SmtpCredentialRepo) Create(ctx context.Context, c *domain.SmtpCredential) error {
	p := mappers.SmtpCredentialToPersistence(*c)
	if err := r.db.WithContext(ctx).Create(&p).Error; err != nil {
		return err
	}
	*c = mappers.SmtpCredentialToDomain(p)
	return nil
}

// Update persists a full save and writes the refreshed timestamps back.
func (r *SmtpCredentialRepo) Update(ctx context.Context, c *domain.SmtpCredential) error {
	p := mappers.SmtpCredentialToPersistence(*c)
	if err := r.db.WithContext(ctx).Save(&p).Error; err != nil {
		return err
	}
	*c = mappers.SmtpCredentialToDomain(p)
	return nil
}

// ClearDefaults sets is_default=false on every credential for the given user.
func (r *SmtpCredentialRepo) ClearDefaults(ctx context.Context, userID string) error {
	return r.db.WithContext(ctx).
		Model(&pmodels.SmtpCredential{}).
		Where("user_id = ?", userID).
		UpdateColumn("is_default", false).Error
}

// ─── send feature's SenderRepo port ────────────────────────────────────────────

// ListByUser returns a user's credentials ordered is_default DESC,
// sent_count DESC (the sender picker order).
func (r *SmtpCredentialRepo) ListByUser(ctx context.Context, userID string) ([]domain.SmtpCredential, error) {
	var rows []pmodels.SmtpCredential
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("is_default DESC, sent_count DESC").
		Find(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]domain.SmtpCredential, len(rows))
	for i, p := range rows {
		out[i] = mappers.SmtpCredentialToDomain(p)
	}
	return out, nil
}

// FindBySenderID loads one credential by id. A miss returns (nil, nil) so the
// dispatch use-case can fall back to mock/dev sending without treating an unknown
// sender as a hard error.
func (r *SmtpCredentialRepo) FindBySenderID(ctx context.Context, senderID string) (*domain.SmtpCredential, error) {
	var p pmodels.SmtpCredential
	err := r.db.WithContext(ctx).First(&p, "id = ?", senderID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	d := mappers.SmtpCredentialToDomain(p)
	return &d, nil
}

// IncrementSentCount atomically bumps sent_count on a credential.
func (r *SmtpCredentialRepo) IncrementSentCount(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).
		Model(&pmodels.SmtpCredential{}).
		Where("id = ?", id).
		UpdateColumn("sent_count", gorm.Expr("sent_count + 1")).Error
}

// ─── dashboard feature's SenderReader port ──────────────────────────────────────

// TopSendersByUser returns a user's top-N credentials by send volume, for the
// dashboard widget. An empty result stays nil (JSON null) to match the legacy
// widget, which passed the raw gorm slice straight to the envelope.
func (r *SmtpCredentialRepo) TopSendersByUser(ctx context.Context, userID string, limit int) ([]domain.SmtpCredential, error) {
	var rows []pmodels.SmtpCredential
	if err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("sent_count DESC").
		Limit(limit).
		Find(&rows).Error; err != nil {
		return nil, err
	}
	var out []domain.SmtpCredential
	for _, p := range rows {
		out = append(out, mappers.SmtpCredentialToDomain(p))
	}
	return out, nil
}

// TopSendersGlobal returns the top-N credentials across all users by send volume,
// used only when the requester is a superadmin. An empty result stays nil.
func (r *SmtpCredentialRepo) TopSendersGlobal(ctx context.Context, limit int) ([]domain.SmtpCredential, error) {
	var rows []pmodels.SmtpCredential
	if err := r.db.WithContext(ctx).
		Order("sent_count DESC").
		Limit(limit).
		Find(&rows).Error; err != nil {
		return nil, err
	}
	var out []domain.SmtpCredential
	for _, p := range rows {
		out = append(out, mappers.SmtpCredentialToDomain(p))
	}
	return out, nil
}
