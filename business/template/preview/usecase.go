// Package preview is the "template preview sample data" use-case behind
// POST /api/v1/templates/preview. It is pure computation (no ports): the sample token
// map is the named taxpayer merge-variable set (@name, @taxid, … @controller) with each
// variable's example value, sourced from the shared mergevars registry — so the preview
// substitutes exactly the tokens the editor advertises and the send path fills. There
// is no date-format handling and no date sample values (sends are taxpayer-only).
package preview

import "email-service-app/business/_cores/mergevars"

// UseCase builds the sample-token map used to preview a template.
type UseCase struct{}

// Execute returns the sample token→value map (@name → "John Doe Enterprises Ltd", …).
func (uc UseCase) Execute() map[string]interface{} {
	return mergevars.Sample()
}
