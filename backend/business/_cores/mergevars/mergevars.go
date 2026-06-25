// Package mergevars is the SINGLE source of truth for the template merge variables —
// the @-tokens an officer drops into an email subject/body that the send path
// personalises per recipient. Because sends are restricted to taxpayers, every
// variable maps to a field on models.Taxpayer: there are no positional @Nparam tokens
// and no date tokens (both removed). Three call sites read THIS list so they can never
// drift:
//
//   - querydetails — advertises the set to the template editor (Fields)
//   - preview       — renders a static sample with it (Sample)
//   - send/dispatch — substitutes it per recipient at send time (Apply)
//
// Keys are kept as short as possible (@name, not @taxpayer_name) per the product spec.
package mergevars

import (
	"strings"

	"email-service-app/business/_cores/models"
)

// Var is one merge variable: the @-token the user types, a human Label + Example for
// the editor's variable picker, and Value — how the token's replacement is pulled from
// a taxpayer at preview / send time.
type Var struct {
	Key     string
	Label   string
	Example string
	Value   func(models.Taxpayer) string
}

// List is the ordered taxpayer variable set (display order in the editor's picker).
// No key is a prefix of another, so substitution order is irrelevant for correctness.
var List = []Var{
	{"@name", "Taxpayer name", "John Doe Enterprises Ltd", func(t models.Taxpayer) string { return t.Name }},
	{"@taxid", "Tax ID", "12345678-0001", func(t models.Taxpayer) string { return t.TaxpayerID }},
	{"@email", "Email address", "billing@example.com", func(t models.Taxpayer) string { return t.Email }},
	{"@address", "Registered address", "12 Broad Street, Lagos Island", func(t models.Taxpayer) string { return t.Address }},
	{"@office", "Tax office", "Lagos Mainland", func(t models.Taxpayer) string { return t.OfficeName }},
	{"@state", "State", "Lagos", func(t models.Taxpayer) string { return t.StateName }},
	{"@controller", "Tax controller", "Mrs. A. Adeyemi", func(t models.Taxpayer) string { return t.TCName }},
}

// Apply substitutes every taxpayer variable in text with the recipient's value. Used by
// the send path to personalise the subject and body per recipient.
func Apply(text string, t models.Taxpayer) string {
	out := text
	for _, v := range List {
		out = strings.ReplaceAll(out, v.Key, v.Value(t))
	}
	return out
}

// Fields renders the variable set for the editor metadata endpoint as
// [{key,label,example,category}] — category is fixed to "taxpayer".
func Fields() []map[string]string {
	out := make([]map[string]string, 0, len(List))
	for _, v := range List {
		out = append(out, map[string]string{
			"key":      v.Key,
			"label":    v.Label,
			"example":  v.Example,
			"category": "taxpayer",
		})
	}
	return out
}

// Sample renders a token→example-value map for the static template preview.
func Sample() map[string]interface{} {
	out := make(map[string]interface{}, len(List))
	for _, v := range List {
		out[v.Key] = v.Example
	}
	return out
}
