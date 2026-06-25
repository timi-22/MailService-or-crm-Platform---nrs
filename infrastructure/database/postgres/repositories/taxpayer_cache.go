package repositories

import (
	"context"
	"strings"

	domain "email-service-app/business/_cores/models"
	sendcontracts "email-service-app/business/send/_shared/contracts"
	"email-service-app/infrastructure/database/postgres/mappers"
	pmodels "email-service-app/infrastructure/database/postgres/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/logger"
)

// TaxpayerRepo is the GORM-backed adapter for the LOCAL taxpayer cache —
// taxpayer_details plus the cached_offices / cached_states name tables. The sync
// worker WRITES it (UpsertOffices / UpsertStates nightly, UpsertTaxpayers every 2h);
// the recipient audience-builder READS it (Search + the ListOffices / ListStates
// filter-option listers). All three tables live in the main DB, so a recipient
// filter never crosses into the external firs_* sources.
type TaxpayerRepo struct {
	db *gorm.DB
}

// Compile-time proof the adapter satisfies the send feature's audience-builder port.
var _ sendcontracts.TaxpayerAudienceRepo = (*TaxpayerRepo)(nil)

// NewTaxpayerRepo adopts a live gorm handle on the main DB.
func NewTaxpayerRepo(db *gorm.DB) *TaxpayerRepo {
	return &TaxpayerRepo{db: db}
}

// ── Cache writes (sync worker) ──────────────────────────────────────────────

// silentWrites returns a session with its SQL logger muted. The cache upserts are
// bulk batch writes (CreateInBatches of up to 500 rows) whose multi-row ON CONFLICT
// statements routinely cross GORM's slow-query threshold; logging each full
// statement floods the log on every sync run. The mute is scoped to these writes
// only — the read/hot path keeps the connection's normal slow-query / error logging.
func (r *TaxpayerRepo) silentWrites() *gorm.DB {
	return r.db.Session(&gorm.Session{Logger: r.db.Logger.LogMode(logger.Silent)})
}

// UpsertOffices refreshes cached_offices by office_id (idempotent). name/state_id/
// tax_controller/synced_at are overwritten on conflict so a renamed, re-homed, or
// re-controlled office propagates on the next nightly run. Batched to keep a large
// IDM roll off one statement.
func (r *TaxpayerRepo) UpsertOffices(ctx context.Context, offices []pmodels.CachedOffice) (int, error) {
	if len(offices) == 0 {
		return 0, nil
	}
	res := r.silentWrites().WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "office_id"}},
			DoUpdates: clause.AssignmentColumns([]string{"name", "state_id", "tax_controller", "synced_at", "updated_at"}),
		}).
		CreateInBatches(&offices, 500)
	return int(res.RowsAffected), res.Error
}

// UpsertStates refreshes cached_states by state_id (idempotent).
func (r *TaxpayerRepo) UpsertStates(ctx context.Context, states []pmodels.CachedState) (int, error) {
	if len(states) == 0 {
		return 0, nil
	}
	res := r.silentWrites().WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "state_id"}},
			DoUpdates: clause.AssignmentColumns([]string{"name", "synced_at", "updated_at"}),
		}).
		CreateInBatches(&states, 500)
	return int(res.RowsAffected), res.Error
}

// UpsertTaxpayers refreshes taxpayer_details by taxpayer_id (idempotent). The
// office_name / state_name are already denormalised onto each row by the sync
// service (joined from the local cache maps), so this is a straight columnar
// overwrite — no cross-DB lookup at write time.
func (r *TaxpayerRepo) UpsertTaxpayers(ctx context.Context, rows []pmodels.TaxpayerDetail) (int, error) {
	if len(rows) == 0 {
		return 0, nil
	}
	res := r.silentWrites().WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "taxpayer_id"}},
			DoUpdates: clause.AssignmentColumns([]string{
				"tin", "name", "email", "phone",
				"office_id", "office_name", "state_id", "state_name", "tc_name",
				"address", "status", "synced_at", "updated_at",
			}),
		}).
		CreateInBatches(&rows, 500)
	return int(res.RowsAffected), res.Error
}

// ── Name maps (the office/state → name join, read once per taxpayer sync) ────

// OfficeMaps returns office_id→name, office_id→state_id, and office_id→tax_controller
// in a single read of the (small) cached_offices table. The taxpayer sync uses the
// first to denormalise the office name, the second to backfill a taxpayer row that
// carries only an office, and the third to denormalise the controller name (tc_name).
func (r *TaxpayerRepo) OfficeMaps(ctx context.Context) (names map[int]string, states map[int]int, controllers map[int]string, err error) {
	var rows []pmodels.CachedOffice
	if err = r.db.WithContext(ctx).Find(&rows).Error; err != nil {
		return nil, nil, nil, err
	}
	names = make(map[int]string, len(rows))
	states = make(map[int]int, len(rows))
	controllers = make(map[int]string, len(rows))
	for _, o := range rows {
		names[o.OfficeID] = o.Name
		states[o.OfficeID] = o.StateID
		controllers[o.OfficeID] = o.TaxController
	}
	return names, states, controllers, nil
}

// StateNames returns state_id→name for denormalising the state name onto taxpayer
// rows.
func (r *TaxpayerRepo) StateNames(ctx context.Context) (map[int]string, error) {
	var rows []pmodels.CachedState
	if err := r.db.WithContext(ctx).Find(&rows).Error; err != nil {
		return nil, err
	}
	m := make(map[int]string, len(rows))
	for _, s := range rows {
		m[s.StateID] = s.Name
	}
	return m, nil
}

// ── Reads (recipient audience-builder — satisfies sendcontracts.TaxpayerAudienceRepo) ──

// applyFilter layers the active predicates of an audience query onto a builder.
// Shared by the count and page reads in Search so the two always agree.
func (r *TaxpayerRepo) applyFilter(q *gorm.DB, f sendcontracts.TaxpayerQuery) *gorm.DB {
	// Positive selectors.
	if len(f.OfficeIDs) > 0 {
		q = q.Where("office_id IN ?", f.OfficeIDs)
	}
	if len(f.StateIDs) > 0 {
		q = q.Where("state_id IN ?", f.StateIDs)
	}
	if tin := strings.TrimSpace(f.TIN); tin != "" {
		q = q.Where("lower(tin) = lower(?)", tin)
	}
	if s := strings.TrimSpace(f.Search); s != "" {
		like := "%" + strings.ToLower(s) + "%"
		q = q.Where("lower(name) LIKE ? OR lower(email) LIKE ? OR lower(tin) LIKE ?", like, like, like)
	}
	// "Except" exclusions — applied after the selectors so a user can target a wide
	// set ("these states") and carve specific offices / states / tax IDs back out.
	if len(f.ExceptOfficeIDs) > 0 {
		q = q.Where("office_id NOT IN ?", f.ExceptOfficeIDs)
	}
	if len(f.ExceptStateIDs) > 0 {
		q = q.Where("state_id NOT IN ?", f.ExceptStateIDs)
	}
	if len(f.ExceptTaxIDs) > 0 {
		q = q.Where("taxpayer_id NOT IN ?", f.ExceptTaxIDs)
	}
	return q
}

// ByTaxIDs returns the cached taxpayers whose taxpayer_id is in the given set,
// name-ordered, with NO coverage filter — the by-tax-IDs resolve use-case partitions
// the result against the caller's reachable offices so it can tell "not found" apart
// from "outside your coverage". An empty set yields an empty slice (never a full scan).
func (r *TaxpayerRepo) ByTaxIDs(ctx context.Context, taxids []string) ([]domain.Taxpayer, error) {
	if len(taxids) == 0 {
		return []domain.Taxpayer{}, nil
	}
	var rows []pmodels.TaxpayerDetail
	if err := r.db.WithContext(ctx).
		Where("taxpayer_id IN ?", taxids).
		Order("name").
		Find(&rows).Error; err != nil {
		return nil, err
	}
	return mappers.TaxpayerListToDomain(rows), nil
}

// Search returns a filtered, name-ordered page of taxpayers (as domain twins) plus
// the total matching the filter — so the audience-builder can show "N match" and
// offer to add them all even when the page is smaller. Limit is clamped to [1,5000]
// (default 100); a send pulls the whole audience with a large limit.
func (r *TaxpayerRepo) Search(ctx context.Context, f sendcontracts.TaxpayerQuery) ([]domain.Taxpayer, int64, error) {
	var total int64
	if err := r.applyFilter(r.db.WithContext(ctx).Model(&pmodels.TaxpayerDetail{}), f).
		Count(&total).Error; err != nil {
		return nil, 0, err
	}

	limit := f.Limit
	if limit <= 0 || limit > 5000 {
		limit = 100
	}
	offset := f.Offset
	if offset < 0 {
		offset = 0
	}

	var rows []pmodels.TaxpayerDetail
	if err := r.applyFilter(r.db.WithContext(ctx).Model(&pmodels.TaxpayerDetail{}), f).
		Order("name").
		Limit(limit).Offset(offset).
		Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	return mappers.TaxpayerListToDomain(rows), total, nil
}

// ── Filter-option listers (FE dropdowns) ────────────────────────────────────

// ListOffices returns every cached office (name-ordered) as the office filter
// options for the audience-builder's multi-select.
func (r *TaxpayerRepo) ListOffices(ctx context.Context) ([]domain.TaxpayerOffice, error) {
	var rows []pmodels.CachedOffice
	if err := r.db.WithContext(ctx).Order("name").Find(&rows).Error; err != nil {
		return nil, err
	}
	return mappers.TaxpayerOfficeListToDomain(rows), nil
}

// ListStates returns every cached state (name-ordered) as the state filter options.
func (r *TaxpayerRepo) ListStates(ctx context.Context) ([]domain.TaxpayerState, error) {
	var rows []pmodels.CachedState
	if err := r.db.WithContext(ctx).Order("name").Find(&rows).Error; err != nil {
		return nil, err
	}
	return mappers.TaxpayerStateListToDomain(rows), nil
}
