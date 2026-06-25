package repositories

import (
	"context"

	pmodels "email-service-app/infrastructure/database/postgres/models"

	"gorm.io/gorm"
)

// ── Real external schema (FIRS) — the SINGLE point of change if the DBs differ ──
//
// These readers issue read-only raw SQL against the external sources opened by the
// connection.Registry (firs_idm, firs_tax_payers_registration). Each SELECT aliases
// its output columns to our cache-model `gorm:"column:…"` tags so GORM's Scan maps
// them directly. The identifiers below are the REAL FIRS schema, mirrored from the
// sibling services (notification-service / debt-mgt-service / report-service):
//
//   - firs_tax_payers_registration.tbl_taxpayers — camelCase, double-quoted columns.
//     The display name is businessName, falling back to individualName. The office id
//     ("taxOffice") lives ON the taxpayer row, so there is NO ledger join: coverage
//     scoping reads office straight from here. There is no state on the taxpayer —
//     state is the office's state, backfilled by the sync from the office cache.
//   - firs_idm."sys-idm-office" — id, title (name), "taxController" (the controller
//     NAME, a plain column), "stateId". Hyphenated table name MUST stay quoted.
//   - firs_idm.sys_idm_states — id, title (the state name).
//
// If a source's real table/column names differ in an environment, edit only these
// constants — the sync service and cache repo are schema-agnostic.
const (
	// firs_idm — authoritative office name + tax-controller name + state link.
	sqlIDMOffices = `SELECT o.id AS office_id, BTRIM(o.title) AS name, ` +
		`o."taxController" AS tax_controller, o."stateId" AS state_id ` +
		`FROM "sys-idm-office" o`

	// firs_idm — authoritative state names.
	sqlIDMStates = `SELECT s.id AS state_id, BTRIM(s.title) AS name FROM sys_idm_states s`

	// firs_tax_payers_registration — the taxpayer roll. taxId is both our PK and TIN
	// (they are the same number in FIRS). office_id is read straight off "taxOffice"
	// (guarded to a clean int; 0 when absent/non-numeric). state_id / office_name /
	// state_name / tc_name are deliberately NOT read here — the sync service backfills
	// the state and denormalises the names from the local cache, so this read never
	// crosses into firs_idm. Rows without a usable email are skipped at source: an
	// email-recipient cache has no use for them (this is source-data hygiene, not the
	// per-send DNS validation that was removed).
	sqlRegistrationTaxpayers = `SELECT "taxId" AS taxpayer_id, ` +
		`"taxId" AS tin, ` +
		`COALESCE(NULLIF("businessName", ''), "individualName") AS name, ` +
		`LOWER(BTRIM("businessEmail")) AS email, ` +
		`"businessPhoneNumber" AS phone, ` +
		`"businessAddress" AS address, ` +
		`CASE WHEN BTRIM("taxOffice"::text) ~ '^[0-9]+$' THEN BTRIM("taxOffice"::text)::int ELSE 0 END AS office_id, ` +
		`"accountStatus" AS status ` +
		`FROM tbl_taxpayers ` +
		`WHERE "taxId" IS NOT NULL AND BTRIM("taxId") <> '' ` +
		`AND BTRIM("businessEmail") <> '' ` +
		`AND "businessEmail" NOT ILIKE 'INACTIVE-%' ` +
		`AND "businessEmail" LIKE '%@%'`
)

// IDMSource reads office/state names from a firs_idm database handle.
type IDMSource struct {
	db *gorm.DB
}

// NewIDMSource adopts an external firs_idm gorm handle (from the registry).
func NewIDMSource(db *gorm.DB) *IDMSource { return &IDMSource{db: db} }

// Offices reads every office (office_id, name, tax_controller, state_id) from firs_idm.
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

// Taxpayers reads the taxpayer roll from firs_tax_payers_registration. The returned
// rows carry an office_id but no state_id / office_name / state_name / tc_name /
// synced_at — the sync service backfills the state from the office and denormalises
// the names from the local cache before the upsert.
func (s *RegistrationSource) Taxpayers(ctx context.Context) ([]pmodels.TaxpayerDetail, error) {
	var rows []pmodels.TaxpayerDetail
	if err := s.db.WithContext(ctx).Raw(sqlRegistrationTaxpayers).Scan(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}
