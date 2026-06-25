// Package querydetails is the "template merge-field metadata" use-case behind
// GET /api/v1/templates/meta/query-details. It is pure computation (no ports): the
// field list is the taxpayer merge-variable set (@name, @taxid, @email, @address,
// @office, @state, @controller) sourced from the shared mergevars registry — the same
// list the preview renders and the send path substitutes, so the editor can never
// advertise a token the send path won't fill. The legacy @Nparam placeholders and the
// @today / @this_month / @this_year date tokens have been removed (sends are
// taxpayer-only; dates are no longer a variable).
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
