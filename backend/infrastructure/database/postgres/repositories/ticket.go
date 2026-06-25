package repositories

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	domain "email-service-app/business/_cores/models"
	supportcontracts "email-service-app/business/support/_shared/contracts"
	"email-service-app/infrastructure/database/postgres/mappers"
	pmodels "email-service-app/infrastructure/database/postgres/models"

	"gorm.io/gorm"
)

// TicketRepo is the GORM-backed adapter for the support-case aggregate.
type TicketRepo struct {
	db *gorm.DB
}

var _ supportcontracts.TicketRepo = (*TicketRepo)(nil)

// NewTicketRepo adopts a live gorm handle.
func NewTicketRepo(db *gorm.DB) *TicketRepo { return &TicketRepo{db: db} }

// Create inserts a new ticket and writes the minted id + timestamps back.
func (r *TicketRepo) Create(ctx context.Context, t *domain.Ticket) error {
	p := mappers.TicketToPersistence(*t)
	if err := r.db.WithContext(ctx).Create(&p).Error; err != nil {
		return err
	}
	*t = mappers.TicketToDomain(p)
	return nil
}

// Update persists every column of an existing ticket.
func (r *TicketRepo) Update(ctx context.Context, t *domain.Ticket) error {
	p := mappers.TicketToPersistence(*t)
	if err := r.db.WithContext(ctx).Save(&p).Error; err != nil {
		return err
	}
	*t = mappers.TicketToDomain(p)
	return nil
}

// FindByID loads one ticket, mapping a miss to ErrTicketNotFound.
func (r *TicketRepo) FindByID(ctx context.Context, id string) (domain.Ticket, error) {
	var p pmodels.Ticket
	err := r.db.WithContext(ctx).First(&p, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.Ticket{}, supportcontracts.ErrTicketNotFound
	}
	if err != nil {
		return domain.Ticket{}, err
	}
	return mappers.TicketToDomain(p), nil
}

// List returns one filtered, paginated page of tickets plus the total count.
func (r *TicketRepo) List(ctx context.Context, q supportcontracts.TicketQuery) ([]domain.Ticket, int64, error) {
	page, limit := q.Page, q.Limit
	if page < 1 {
		page = 1
	}
	if limit <= 0 || limit > 200 {
		limit = 25
	}

	tx := r.db.WithContext(ctx).Model(&pmodels.Ticket{})
	if q.Status != "" {
		tx = tx.Where("status = ?", q.Status)
	}
	if q.Priority != "" {
		tx = tx.Where("priority = ?", q.Priority)
	}
	if q.Category != "" {
		tx = tx.Where("category = ?", q.Category)
	}
	if q.Channel != "" {
		tx = tx.Where("channel = ?", q.Channel)
	}
	if q.AssignedTo != "" {
		tx = tx.Where("assigned_to = ?", q.AssignedTo)
	}
	if q.ContactID != "" {
		tx = tx.Where("contact_id = ?", q.ContactID)
	}
	if s := strings.TrimSpace(q.Search); s != "" {
		like := "%" + strings.ToLower(s) + "%"
		tx = tx.Where(
			"lower(reference_no) LIKE ? OR lower(subject) LIKE ? OR lower(contact_name) LIKE ?",
			like, like, like,
		)
	}

	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []pmodels.Ticket
	if err := tx.Order("created_at DESC").
		Offset((page - 1) * limit).
		Limit(limit).
		Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	var out []domain.Ticket
	for _, p := range rows {
		out = append(out, mappers.TicketToDomain(p))
	}
	return out, total, nil
}

// Stats returns per-status counts (plus an SLA-overdue tally) for the board header.
func (r *TicketRepo) Stats(ctx context.Context) (supportcontracts.TicketStats, error) {
	var s supportcontracts.TicketStats

	type statusRow struct {
		Status string
		N      int64
	}
	var rows []statusRow
	if err := r.db.WithContext(ctx).
		Model(&pmodels.Ticket{}).
		Select("status, count(*) as n").
		Group("status").
		Scan(&rows).Error; err != nil {
		return s, err
	}
	for _, x := range rows {
		switch x.Status {
		case domain.TicketStatusOpen:
			s.Open = x.N
		case domain.TicketStatusInProgress:
			s.InProgress = x.N
		case domain.TicketStatusOnHold:
			s.OnHold = x.N
		case domain.TicketStatusResolved:
			s.Resolved = x.N
		case domain.TicketStatusClosed:
			s.Closed = x.N
		}
		s.Total += x.N
	}

	if err := r.db.WithContext(ctx).
		Model(&pmodels.Ticket{}).
		Where("status NOT IN ? AND sla_due < ?",
			[]string{domain.TicketStatusResolved, domain.TicketStatusClosed}, time.Now()).
		Count(&s.Overdue).Error; err != nil {
		return s, err
	}
	return s, nil
}

// NextReference mints the next human-readable ticket reference (NRS-T-NNNNNN),
// offset so the first runtime ticket follows the seeded NRS-T-10000x set.
func (r *TicketRepo) NextReference(ctx context.Context) (string, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&pmodels.Ticket{}).Count(&count).Error; err != nil {
		return "", err
	}
	return fmt.Sprintf("NRS-T-%06d", 100001+count), nil
}

// ─── ticket comments ──────────────────────────────────────────────────────────

// TicketCommentRepo is the GORM-backed adapter for a ticket's conversation thread.
type TicketCommentRepo struct {
	db *gorm.DB
}

var _ supportcontracts.TicketCommentRepo = (*TicketCommentRepo)(nil)

// NewTicketCommentRepo adopts a live gorm handle.
func NewTicketCommentRepo(db *gorm.DB) *TicketCommentRepo { return &TicketCommentRepo{db: db} }

// Create inserts a new comment and writes the minted id + timestamps back.
func (r *TicketCommentRepo) Create(ctx context.Context, c *domain.TicketComment) error {
	p := mappers.TicketCommentToPersistence(*c)
	if err := r.db.WithContext(ctx).Create(&p).Error; err != nil {
		return err
	}
	*c = mappers.TicketCommentToDomain(p)
	return nil
}

// ListByTicket returns a ticket's thread oldest-first; internal notes are excluded
// when includeInternal is false (the taxpayer-facing view).
func (r *TicketCommentRepo) ListByTicket(ctx context.Context, ticketID string, includeInternal bool) ([]domain.TicketComment, error) {
	tx := r.db.WithContext(ctx).Where("ticket_id = ?", ticketID)
	if !includeInternal {
		tx = tx.Where("is_internal = ?", false)
	}
	var rows []pmodels.TicketComment
	if err := tx.Order("created_at ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	return mappers.TicketCommentsToDomain(rows), nil
}
