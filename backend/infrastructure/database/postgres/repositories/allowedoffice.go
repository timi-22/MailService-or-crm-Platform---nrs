package repositories

import (
	"context"

	pmodels "email-service-app/infrastructure/database/postgres/models"
	"email-service-app/infrastructure/claims"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// AllowedOfficeRepo is the GORM-backed adapter for config_allowed_officeids — the
// persistent record behind infrastructure/claims.Gate. The boot path Ensures the configured
// set exists (idempotent upsert) and Lists it back to build the gate.
type AllowedOfficeRepo struct {
	db *gorm.DB
}

// NewAllowedOfficeRepo adopts a live gorm handle.
func NewAllowedOfficeRepo(db *gorm.DB) *AllowedOfficeRepo {
	return &AllowedOfficeRepo{db: db}
}

// List returns every allowed office as the gate's value type.
func (r *AllowedOfficeRepo) List(ctx context.Context) ([]claims.AllowedOffice, error) {
	var rows []pmodels.ConfigAllowedOffice
	if err := r.db.WithContext(ctx).Order("office_id").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]claims.AllowedOffice, 0, len(rows))
	for _, row := range rows {
		out = append(out, claims.AllowedOffice{OfficeID: row.OfficeID, Coverage: row.Coverage, Label: row.Label})
	}
	return out, nil
}

// Ensure upserts the configured allowed offices by office_id (idempotent): a fresh
// office is inserted, an existing one has its coverage/label refreshed. Safe to run
// on every boot.
func (r *AllowedOfficeRepo) Ensure(ctx context.Context, offices []claims.AllowedOffice) error {
	rows := make([]pmodels.ConfigAllowedOffice, 0, len(offices))
	for _, o := range offices {
		if o.OfficeID == 0 {
			continue
		}
		cov := o.Coverage
		if cov == "" {
			cov = claims.CoverageOffice
		}
		rows = append(rows, pmodels.ConfigAllowedOffice{OfficeID: o.OfficeID, Coverage: cov, Label: o.Label})
	}
	if len(rows) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "office_id"}},
			DoUpdates: clause.AssignmentColumns([]string{"coverage", "label", "updated_at"}),
		}).
		Create(&rows).Error
}
