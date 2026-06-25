package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	domain "email-service-app/business/_cores/models"
	crmcontracts "email-service-app/business/crm/_shared/contracts"
	"email-service-app/infrastructure/database/postgres/mappers"
	pmodels "email-service-app/infrastructure/database/postgres/models"

	"gorm.io/gorm"
)

// ContactRepo is the GORM-backed adapter for the CRM's contact aggregate.
type ContactRepo struct {
	db *gorm.DB
}

var _ crmcontracts.ContactRepo = (*ContactRepo)(nil)

// NewContactRepo adopts a live gorm handle.
func NewContactRepo(db *gorm.DB) *ContactRepo { return &ContactRepo{db: db} }

// Create inserts a new contact and writes the minted id + timestamps back.
func (r *ContactRepo) Create(ctx context.Context, c *domain.Contact) error {
	p := mappers.ContactToPersistence(*c)
	if err := r.db.WithContext(ctx).Create(&p).Error; err != nil {
		return err
	}
	*c = mappers.ContactToDomain(p)
	return nil
}

// Update persists every column of an existing contact (load-mutate-save).
func (r *ContactRepo) Update(ctx context.Context, c *domain.Contact) error {
	p := mappers.ContactToPersistence(*c)
	if err := r.db.WithContext(ctx).Save(&p).Error; err != nil {
		return err
	}
	*c = mappers.ContactToDomain(p)
	return nil
}

// FindByID loads one contact, mapping a miss to ErrContactNotFound.
func (r *ContactRepo) FindByID(ctx context.Context, id string) (domain.Contact, error) {
	var p pmodels.Contact
	err := r.db.WithContext(ctx).First(&p, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.Contact{}, crmcontracts.ErrContactNotFound
	}
	if err != nil {
		return domain.Contact{}, err
	}
	return mappers.ContactToDomain(p), nil
}

// List returns one filtered, paginated page of contacts plus the total count.
func (r *ContactRepo) List(ctx context.Context, q crmcontracts.ContactQuery) ([]domain.Contact, int64, error) {
	page, limit := q.Page, q.Limit
	if page < 1 {
		page = 1
	}
	if limit <= 0 || limit > 200 {
		limit = 25
	}

	tx := r.db.WithContext(ctx).Model(&pmodels.Contact{})
	if q.OwnerID != "" {
		tx = tx.Where("owner_id = ?", q.OwnerID)
	}
	if q.Status != "" {
		tx = tx.Where("status = ?", q.Status)
	}
	if q.ContactType != "" {
		tx = tx.Where("contact_type = ?", q.ContactType)
	}
	if q.State != "" {
		tx = tx.Where("state = ?", q.State)
	}
	if q.TaxOffice != "" {
		tx = tx.Where("tax_office = ?", q.TaxOffice)
	}
	if q.Channel != "" {
		tx = tx.Where("preferred_channel = ?", q.Channel)
	}
	if s := strings.TrimSpace(q.Search); s != "" {
		like := "%" + strings.ToLower(s) + "%"
		tx = tx.Where(
			"lower(full_name) LIKE ? OR lower(email) LIKE ? OR lower(company) LIKE ? OR lower(tin) LIKE ?",
			like, like, like, like,
		)
	}
	// Tags ANY-match: OR of single-element jsonb containment checks.
	if len(q.Tags) > 0 {
		var clauses []string
		var args []interface{}
		for _, t := range q.Tags {
			if t == "" {
				continue
			}
			b, _ := json.Marshal([]string{t})
			clauses = append(clauses, "tags @> ?::jsonb")
			args = append(args, string(b))
		}
		if len(clauses) > 0 {
			tx = tx.Where("("+strings.Join(clauses, " OR ")+")", args...)
		}
	}

	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []pmodels.Contact
	if err := tx.Order("created_at DESC").
		Offset((page - 1) * limit).
		Limit(limit).
		Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	var out []domain.Contact
	for _, p := range rows {
		out = append(out, mappers.ContactToDomain(p))
	}
	return out, total, nil
}

// Delete removes a contact by id.
func (r *ContactRepo) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&pmodels.Contact{}, "id = ?", id).Error
}

// BulkCreate inserts many contacts in one statement, returning the inserted count.
func (r *ContactRepo) BulkCreate(ctx context.Context, cs []domain.Contact) (int, error) {
	if len(cs) == 0 {
		return 0, nil
	}
	ps := make([]pmodels.Contact, len(cs))
	for i := range cs {
		ps[i] = mappers.ContactToPersistence(cs[i])
	}
	res := r.db.WithContext(ctx).Create(&ps)
	return int(res.RowsAffected), res.Error
}

// FindByIDs loads a set of contacts (static-segment expansion / bulk targeting).
func (r *ContactRepo) FindByIDs(ctx context.Context, ids []string) ([]domain.Contact, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var rows []pmodels.Contact
	if err := r.db.WithContext(ctx).Where("id IN ?", ids).Find(&rows).Error; err != nil {
		return nil, err
	}
	return mappers.ContactsToDomain(rows), nil
}

// Touch stamps last_contacted_at after a contact is messaged.
func (r *ContactRepo) Touch(ctx context.Context, id string, at time.Time) error {
	if id == "" {
		return nil
	}
	return r.db.WithContext(ctx).
		Model(&pmodels.Contact{}).
		Where("id = ?", id).
		UpdateColumn("last_contacted_at", at).Error
}
