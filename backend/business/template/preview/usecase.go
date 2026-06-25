// Package preview is the "template preview sample data" use-case behind
// POST /api/v1/templates/preview. It is pure computation (no ports): the sample
// token map is derived from the current date in the requested format. The body is
// byte-identical to the legacy email service's PreviewSampleData (unknown formats
// fall back to "02 Jan 2006").
package preview

import (
	"fmt"
	"time"
)

// UseCase builds the sample-token map used to preview a template.
type UseCase struct{}

// Execute returns the full sample-token map for the given date format. Only a
// fixed allow-list of formats is honoured; anything else (including the empty
// string) falls back to "02 Jan 2006". Month/year tokens always use their own
// fixed layouts regardless of the requested date format.
func (uc UseCase) Execute(dateFormat string) map[string]interface{} {
	if dateFormat == "" {
		dateFormat = "02 Jan 2006"
	}
	// Only accept known formats.
	switch dateFormat {
	case "02/01/2006", "01/02/2006", "2006-01-02", "January 02, 2006", "02 January 2006":
	default:
		dateFormat = "02 Jan 2006"
	}
	ordinals := []string{"", "1st", "2nd", "3rd", "4th", "5th", "6th", "7th", "8th", "9th", "10th",
		"11th", "12th", "13th", "14th", "15th", "16th", "17th", "18th", "19th", "20th",
		"21st", "22nd", "23rd", "24th", "25th", "26th", "27th", "28th", "29th", "30th"}
	now := time.Now()
	sample := map[string]interface{}{
		"@1stparam": "John Doe Enterprises Ltd", "@2ndparam": "12345678-0001",
		"@3rdparam": "Lagos Mainland", "@4thparam": "12 Broad Street, Lagos Island",
		"@5thparam": "January 2025", "@6thparam": "NGN 450,000.00",
		"@7thparam": now.Format(dateFormat), "@8thparam": "REF-2026-04-9821",
		"@9thparam": "Senior Director", "@10thparam": "IT Infrastructure",
		"@today":         now.Format(dateFormat),
		"@today+1":       now.AddDate(0, 0, 1).Format(dateFormat),
		"@today+7":       now.AddDate(0, 0, 7).Format(dateFormat),
		"@today+14":      now.AddDate(0, 0, 14).Format(dateFormat),
		"@today+21":      now.AddDate(0, 0, 21).Format(dateFormat),
		"@today+30":      now.AddDate(0, 0, 30).Format(dateFormat),
		"@today-1":       now.AddDate(0, 0, -1).Format(dateFormat),
		"@today-7":       now.AddDate(0, 0, -7).Format(dateFormat),
		"@today-14":      now.AddDate(0, 0, -14).Format(dateFormat),
		"@today-21":      now.AddDate(0, 0, -21).Format(dateFormat),
		"@today-30":      now.AddDate(0, 0, -30).Format(dateFormat),
		"@this_month":    now.Format("January 2006"),
		"@this_month+1":  now.AddDate(0, 1, 0).Format("January 2006"),
		"@this_month+3":  now.AddDate(0, 3, 0).Format("January 2006"),
		"@this_month+9":  now.AddDate(0, 9, 0).Format("January 2006"),
		"@this_month+12": now.AddDate(0, 12, 0).Format("January 2006"),
		"@this_month-1":  now.AddDate(0, -1, 0).Format("January 2006"),
		"@this_month-3":  now.AddDate(0, -3, 0).Format("January 2006"),
		"@this_month-9":  now.AddDate(0, -9, 0).Format("January 2006"),
		"@this_month-12": now.AddDate(0, -12, 0).Format("January 2006"),
		"@this_year":     fmt.Sprintf("%d", now.Year()),
		"@this_year+1":   fmt.Sprintf("%d", now.Year()+1),
		"@this_year+3":   fmt.Sprintf("%d", now.Year()+3),
		"@this_year+5":   fmt.Sprintf("%d", now.Year()+5),
		"@this_year-1":   fmt.Sprintf("%d", now.Year()-1),
		"@this_year-3":   fmt.Sprintf("%d", now.Year()-3),
		"@this_year-5":   fmt.Sprintf("%d", now.Year()-5),
	}
	for i := 11; i <= 30; i++ {
		sample[fmt.Sprintf("@%sparam", ordinals[i])] = fmt.Sprintf("Value %d", i)
	}
	return sample
}
