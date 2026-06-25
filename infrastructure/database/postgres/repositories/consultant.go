package repositories

import (
	"context"
	"errors"
	"strings"
	"time"

	domain "email-service-app/business/_cores/models"
	crmcontracts "email-service-app/business/crm/_shared/contracts"
	"email-service-app/infrastructure/database/postgres/mappers"
	pmodels "email-service-app/infrastructure/database/postgres/models"

	"gorm.io/gorm"
)

// ConsultantRepo is the GORM-backed adapter for the CRM's locally-managed
// consultant directory. It mirrors ContactRepo so the two contact sources (the
// synced taxpayer roll + this curated table) read through the same shape.
type ConsultantRepo struct {
	db *gorm.DB
}

var _ crmcontracts.ConsultantRepo = (*ConsultantRepo)(nil)

// NewConsultantRepo adopts a live gorm handle.
func NewConsultantRepo(db *gorm.DB) *ConsultantRepo { return &ConsultantRepo{db: db} }

// Create inserts a new consultant and writes the minted id + timestamps back.
func (r *ConsultantRepo) Create(ctx context.Context, c *domain.Consultant) error {
	p := mappers.ConsultantToPersistence(*c)
	if err := r.db.WithContext(ctx).Create(&p).Error; err != nil {
		return err
	}
	*c = mappers.ConsultantToDomain(p)
	return nil
}

// Update persists every column of an existing consultant (load-mutate-save).
func (r *ConsultantRepo) Update(ctx context.Context, c *domain.Consultant) error {
	p := mappers.ConsultantToPersistence(*c)
	if err := r.db.WithContext(ctx).Save(&p).Error; err != nil {
		return err
	}
	*c = mappers.ConsultantToDomain(p)
	return nil
}

// FindByID loads one consultant, mapping a miss to ErrConsultantNotFound.
func (r *ConsultantRepo) FindByID(ctx context.Context, id string) (domain.Consultant, error) {
	var p pmodels.Consultant
	err := r.db.WithContext(ctx).First(&p, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.Consultant{}, crmcontracts.ErrConsultantNotFound
	}
	if err != nil {
		return domain.Consultant{}, err
	}
	return mappers.ConsultantToDomain(p), nil
}

// List returns one filtered, paginated page of consultants plus the total count.
func (r *ConsultantRepo) List(ctx context.Context, q crmcontracts.ConsultantQuery) ([]domain.Consultant, int64, error) {
	page, limit := q.Page, q.Limit
	if page < 1 {
		page = 1
	}
	if limit <= 0 || limit > 200 {
		limit = 25
	}

	tx := r.db.WithContext(ctx).Model(&pmodels.Consultant{})
	if q.OwnerID != "" {
		tx = tx.Where("owner_id = ?", q.OwnerID)
	}
	if q.Status != "" {
		tx = tx.Where("status = ?", q.Status)
	}
	if q.State != "" {
		tx = tx.Where("state = ?", q.State)
	}
	if q.TaxOffice != "" {
		tx = tx.Where("tax_office = ?", q.TaxOffice)
	}
	if s := strings.TrimSpace(q.Search); s != "" {
		like := "%" + strings.ToLower(s) + "%"
		tx = tx.Where(
			"lower(full_name) LIKE ? OR lower(email) LIKE ? OR lower(firm) LIKE ? OR lower(tin) LIKE ?",
			like, like, like, like,
		)
	}

	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []pmodels.Consultant
	if err := tx.Order("created_at DESC").
		Offset((page - 1) * limit).
		Limit(limit).
		Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	return mappers.ConsultantsToDomain(rows), total, nil
}

// Delete removes a consultant by id.
func (r *ConsultantRepo) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&pmodels.Consultant{}, "id = ?", id).Error
}

// BulkCreate inserts many consultants in one statement, returning the inserted count.
func (r *ConsultantRepo) BulkCreate(ctx context.Context, cs []domain.Consultant) (int, error) {
	if len(cs) == 0 {
		return 0, nil
	}
	ps := make([]pmodels.Consultant, len(cs))
	for i := range cs {
		ps[i] = mappers.ConsultantToPersistence(cs[i])
	}
	res := r.db.WithContext(ctx).Create(&ps)
	return int(res.RowsAffected), res.Error
}

// FindByIDs loads a set of consultants (bulk targeting / directory expansion).
func (r *ConsultantRepo) FindByIDs(ctx context.Context, ids []string) ([]domain.Consultant, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var rows []pmodels.Consultant
	if err := r.db.WithContext(ctx).Where("id IN ?", ids).Find(&rows).Error; err != nil {
		return nil, err
	}
	return mappers.ConsultantsToDomain(rows), nil
}

// Touch stamps last_contacted_at after a consultant is messaged.
func (r *ConsultantRepo) Touch(ctx context.Context, id string, at time.Time) error {
	if id == "" {
		return nil
	}
	return r.db.WithContext(ctx).
		Model(&pmodels.Consultant{}).
		Where("id = ?", id).
		UpdateColumn("last_contacted_at", at).Error
}
