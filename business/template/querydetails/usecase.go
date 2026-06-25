// Package querydetails is the "template merge-field metadata" use-case behind
// GET /api/v1/templates/meta/query-details. It is pure computation (no ports): the
// field list is the named taxpayer merge-variable set (@name, @taxid, … @controller,
// each named after the taxpayer field it fills) sourced from the shared mergevars
// registry — the
// same list the preview renders and the send path substitutes, so the editor can never
// advertise a token the send path won't fill. There are no date tokens (sends are
// taxpayer-only; dates are not a variable).
package querydetails

import "email-service-app/business/_cores/mergevars"

// UseCase builds the merge-field metadata for the template editor.
type UseCase struct{}

// Execute returns the full merge-field list ({ success, fields }).
func (uc UseCase) Execute() map[string]interface{} {
	return map[string]interface{}{
		"success": true,
		"fields":  mergevars.Fields(),
	}
}
