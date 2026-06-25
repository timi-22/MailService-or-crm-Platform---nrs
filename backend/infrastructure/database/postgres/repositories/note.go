package repositories

import (
	"context"
	"errors"

	domain "email-service-app/business/_cores/models"
	crmcontracts "email-service-app/business/crm/_shared/contracts"
	"email-service-app/infrastructure/database/postgres/mappers"
	pmodels "email-service-app/infrastructure/database/postgres/models"

	"gorm.io/gorm"
)

// NoteRepo is the GORM-backed adapter for contact notes.
type NoteRepo struct {
	db *gorm.DB
}

var _ crmcontracts.NoteRepo = (*NoteRepo)(nil)

// NewNoteRepo adopts a live gorm handle.
func NewNoteRepo(db *gorm.DB) *NoteRepo { return &NoteRepo{db: db} }

// Create inserts a new note and writes the minted id + timestamps back.
func (r *NoteRepo) Create(ctx context.Context, n *domain.Note) error {
	p := mappers.NoteToPersistence(*n)
	if err := r.db.WithContext(ctx).Create(&p).Error; err != nil {
		return err
	}
	*n = mappers.NoteToDomain(p)
	return nil
}

// FindByID loads one note (miss → ErrContactNotFound's sibling: a plain gorm miss
// is surfaced so the use-case can 404).
func (r *NoteRepo) FindByID(ctx context.Context, id string) (domain.Note, error) {
	var p pmodels.Note
	err := r.db.WithContext(ctx).First(&p, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.Note{}, gorm.ErrRecordNotFound
	}
	if err != nil {
		return domain.Note{}, err
	}
	return mappers.NoteToDomain(p), nil
}

// ListByContact returns a contact's notes, pinned first then newest-first.
func (r *NoteRepo) ListByContact(ctx context.Context, contactID string) ([]domain.Note, error) {
	var rows []pmodels.Note
	if err := r.db.WithContext(ctx).
		Where("contact_id = ?", contactID).
		Order("pinned DESC, created_at DESC").
		Find(&rows).Error; err != nil {
		return nil, err
	}
	return mappers.NotesToDomain(rows), nil
}

// Delete removes a note by id.
func (r *NoteRepo) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&pmodels.Note{}, "id = ?", id).Error
}
