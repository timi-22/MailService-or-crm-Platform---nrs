package repositories

import (
	"context"
	"strings"

	domain "email-service-app/business/_cores/models"
	crmcontracts "email-service-app/business/crm/_shared/contracts"

	"gorm.io/gorm"
)

// DirectoryRepo is the GORM-backed READ adapter for the unified contacts
// directory — a UNION ALL over the synced taxpayer roll (taxpayer_details) and the
// locally-managed consultants table, each projected into domain.DirectoryEntry. It
// is read-only: the directory never writes, since the two sources own their writes
// (taxpayer_details via the 2h sync, consultants via the CRM CRUD).
type DirectoryRepo struct {
	db *gorm.DB
}

var _ crmcontracts.DirectoryRepo = (*DirectoryRepo)(nil)

// NewDirectoryRepo adopts a live gorm handle.
func NewDirectoryRepo(db *gorm.DB) *DirectoryRepo { return &DirectoryRepo{db: db} }

// taxpayerSelect projects taxpayer_details into the DirectoryEntry column shape.
// The leading literal tags each row with the RecipientTaxpayer id-space so the row
// can later seed the send-path recipient picker unchanged.
const taxpayerSelect = "SELECT '" + domain.RecipientTaxpayer + "' AS type, taxpayer_id AS id, " +
	"name, email, phone, tin, " +
	"COALESCE(office_name,'') AS office, COALESCE(state_name,'') AS state, " +
	"COALESCE(address,'') AS address, COALESCE(status,'') AS status, '' AS firm " +
	"FROM taxpayer_details"

// consultantSelect projects consultants into the same shape, tagged RecipientConsultant.
const consultantSelect = "SELECT '" + domain.RecipientConsultant + "' AS type, id, " +
	"full_name AS name, email, phone, tin, " +
	"COALESCE(tax_office,'') AS office, COALESCE(state,'') AS state, " +
	"COALESCE(address,'') AS address, COALESCE(status,'') AS status, COALESCE(firm,'') AS firm " +
	"FROM consultants"

// List returns one filtered, paginated page of the unified directory plus the
// total across both sources. Type ("" | taxpayer | consultant) narrows which
// sources participate; an unrecognised Type yields an empty page.
func (r *DirectoryRepo) List(ctx context.Context, q crmcontracts.DirectoryQuery) ([]domain.DirectoryEntry, int64, error) {
	page, limit := q.Page, q.Limit
	if page < 1 {
		page = 1
	}
	if limit <= 0 || limit > 200 {
		limit = 25
	}

	includeTax := q.Type == "" || q.Type == domain.RecipientTaxpayer
	includeCons := q.Type == "" || q.Type == domain.RecipientConsultant
	if !includeTax && !includeCons {
		return []domain.DirectoryEntry{}, 0, nil
	}

	// Build each participating source's SELECT + count, sharing one ordered arg list.
	var selects, counts []string
	var args []any
	if includeTax {
		where, a := directoryWhere(q, "name", "email", "tin", "office_name", "state_name", "status")
		selects = append(selects, taxpayerSelect+where)
		counts = append(counts, "(SELECT count(*) FROM taxpayer_details"+where+")")
		args = append(args, a...)
	}
	if includeCons {
		where, a := directoryWhere(q, "full_name", "email", "tin", "tax_office", "state", "status")
		selects = append(selects, consultantSelect+where)
		counts = append(counts, "(SELECT count(*) FROM consultants"+where+")")
		args = append(args, a...)
	}

	// The count reuses args once (one source) or once-per-source in declared order;
	// the data query reuses the same args again, then appends limit/offset.
	union := strings.Join(selects, " UNION ALL ")
	dataSQL := "SELECT * FROM (" + union + ") AS d ORDER BY lower(name) ASC LIMIT ? OFFSET ?"
	dataArgs := append(append([]any{}, args...), limit, (page-1)*limit)

	var rows []domain.DirectoryEntry
	if err := r.db.WithContext(ctx).Raw(dataSQL, dataArgs...).Scan(&rows).Error; err != nil {
		return nil, 0, err
	}

	countSQL := "SELECT " + strings.Join(counts, " + ") + " AS total"
	var total int64
	if err := r.db.WithContext(ctx).Raw(countSQL, args...).Scan(&total).Error; err != nil {
		return nil, 0, err
	}

	if rows == nil {
		rows = []domain.DirectoryEntry{}
	}
	return rows, total, nil
}

// directoryWhere builds one source's WHERE fragment (with a leading " WHERE ") and
// its ordered args from the shared DirectoryQuery. Only the fixed column-name
// literals are interpolated; every user value is parameterised. Search matches
// name/email/tin; Status is exact (case-insensitive); State/TaxOffice are
// case-insensitive substring matches against the source's own columns.
func directoryWhere(q crmcontracts.DirectoryQuery, nameCol, emailCol, tinCol, officeCol, stateCol, statusCol string) (string, []any) {
	var clauses []string
	var args []any
	if s := strings.TrimSpace(q.Search); s != "" {
		like := "%" + strings.ToLower(s) + "%"
		clauses = append(clauses, "(lower("+nameCol+") LIKE ? OR lower("+emailCol+") LIKE ? OR lower("+tinCol+") LIKE ?)")
		args = append(args, like, like, like)
	}
	if st := strings.TrimSpace(q.Status); st != "" {
		clauses = append(clauses, "lower("+statusCol+") = ?")
		args = append(args, strings.ToLower(st))
	}
	if st := strings.TrimSpace(q.State); st != "" {
		clauses = append(clauses, "lower("+stateCol+") LIKE ?")
		args = append(args, "%"+strings.ToLower(st)+"%")
	}
	if o := strings.TrimSpace(q.TaxOffice); o != "" {
		clauses = append(clauses, "lower("+officeCol+") LIKE ?")
		args = append(args, "%"+strings.ToLower(o)+"%")
	}
	if len(clauses) == 0 {
		return "", nil
	}
	return " WHERE " + strings.Join(clauses, " AND "), args
}
