package repositories

import (
	"context"

	pmodels "email-service-app/infrastructure/database/postgres/models"

	"gorm.io/gorm"
)

// ── Assumed external schema — the SINGLE point of change if the firs_* DBs differ ──
//
// These readers issue read-only raw SQL against the external sources opened by the
// connection.Registry (firs_idm, firs_registration). Each SELECT's output column
// names match our cache-model `gorm:"column:…"` tags so GORM's Scan maps them
// directly. If a source's real table/column names differ in an environment, edit
// only these constants — the sync service and cache repo are schema-agnostic.
const (
	// firs_idm — authoritative office + state names.
	sqlIDMOffices = `SELECT office_id, name, state_id FROM offices`
	sqlIDMStates  = `SELECT state_id, name FROM states`

	// firs_registration — the taxpayer roll. taxpayer_id is the external PK; office_id
	// / state_id link to IDM. office_name / state_name are deliberately NOT read here:
	// the sync service denormalises them from the local cache so this read never
	// crosses into firs_idm.
	sqlRegistrationTaxpayers = `SELECT taxpayer_id, tin, name, email, phone, office_id, state_id, address, status FROM taxpayers`
)

// IDMSource reads office/state names from a firs_idm database handle.
type IDMSource struct {
	db *gorm.DB
}

// NewIDMSource adopts an external firs_idm gorm handle (from the registry).
func NewIDMSource(db *gorm.DB) *IDMSource { return &IDMSource{db: db} }

// Offices reads every office (office_id, name, state_id) from firs_idm.
func (s *IDMSource) Offices(ctx context.Context) ([]pmodels.CachedOffice, error) {
	var rows []pmodels.CachedOffice
	if err := s.db.WithContext(ctx).Raw(sqlIDMOffices).Scan(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

// States reads every state (state_id, name) from firs_idm.
func (s *IDMSource) States(ctx context.Context) ([]pmodels.CachedState, error) {
	var rows []pmodels.CachedState
	if err := s.db.WithContext(ctx).Raw(sqlIDMStates).Scan(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

// RegistrationSource reads taxpayer rows from a firs_registration database handle.
type RegistrationSource struct {
	db *gorm.DB
}

// NewRegistrationSource adopts an external firs_registration gorm handle.
func NewRegistrationSource(db *gorm.DB) *RegistrationSource { return &RegistrationSource{db: db} }

// Taxpayers reads the taxpayer roll from firs_registration. The returned rows carry
// no office_name / state_name / synced_at — the sync service fills those before the
// upsert.
func (s *RegistrationSource) Taxpayers(ctx context.Context) ([]pmodels.TaxpayerDetail, error) {
	var rows []pmodels.TaxpayerDetail
	if err := s.db.WithContext(ctx).Raw(sqlRegistrationTaxpayers).Scan(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}
