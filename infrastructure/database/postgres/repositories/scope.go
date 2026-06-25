package repositories

import (
	domain "email-service-app/business/_cores/models"

	"gorm.io/gorm"
)

// applyOfficeScope narrows a query to the offices a caller's coverage permits,
// filtering on the denormalised office_id column the view tables carry. A NATIONAL
// scope (scope.National) adds no predicate — every office is visible. A
// REGIONAL/OFFICE caller is constrained to scope.OfficeIDs; an empty set fails
// closed (1 = 0) so an unidentified or office-less caller sees nothing rather than
// everything.
//
// column is passed by the caller (e.g. "office_id", or a table-qualified
// "email_logs.office_id" on a join) so one helper serves single-table reads and
// joins alike. The IN ? form is driver-portable — GORM expands the int slice into
// a bound parameter list.
func applyOfficeScope(db *gorm.DB, scope domain.OfficeScope, column string) *gorm.DB {
	if scope.National {
		return db
	}
	if len(scope.OfficeIDs) == 0 {
		return db.Where("1 = 0")
	}
	return db.Where(column+" IN ?", scope.OfficeIDs)
}
