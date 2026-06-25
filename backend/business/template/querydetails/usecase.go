// Package querydetails is the "template merge-field metadata" use-case behind
// GET /api/v1/templates/meta/query-details. It is pure computation (no ports):
// the field list — 30 @Nparam placeholders plus the @today / @this_month /
// @this_year date tokens — is derived from the current date. The body is
// byte-identical to the legacy email service's QueryDetails.
package querydetails

import (
	"fmt"
	"time"
)

// UseCase builds the merge-field metadata for the template editor.
type UseCase struct{}

// Execute returns the full merge-field list ({ success, fields }).
func (uc UseCase) Execute() map[string]interface{} {
	ordinals := []string{"", "1st", "2nd", "3rd", "4th", "5th", "6th", "7th", "8th", "9th", "10th",
		"11th", "12th", "13th", "14th", "15th", "16th", "17th", "18th", "19th", "20th",
		"21st", "22nd", "23rd", "24th", "25th", "26th", "27th", "28th", "29th", "30th"}

	fields := []map[string]string{}
	for i := 1; i <= 30; i++ {
		fields = append(fields, map[string]string{
			"key":      fmt.Sprintf("@%sparam", ordinals[i]),
			"label":    fmt.Sprintf("%s Parameter", ordinals[i]),
			"example":  fmt.Sprintf("Sample value %d", i),
			"category": "params",
		})
	}

	now := time.Now()
	monthFmt := "January 2006"

	dateFields := [][]string{
		{"@today", "Today", now.Format("02 Jan 2006"), "date"},
		{"@today+1", "Today + 1 day", now.AddDate(0, 0, 1).Format("02 Jan 2006"), "date"},
		{"@today+7", "Today + 7 days", now.AddDate(0, 0, 7).Format("02 Jan 2006"), "date"},
		{"@today+14", "Today + 14 days", now.AddDate(0, 0, 14).Format("02 Jan 2006"), "date"},
		{"@today+21", "Today + 21 days", now.AddDate(0, 0, 21).Format("02 Jan 2006"), "date"},
		{"@today+30", "Today + 30 days", now.AddDate(0, 0, 30).Format("02 Jan 2006"), "date"},
		{"@today-1", "Today - 1 day", now.AddDate(0, 0, -1).Format("02 Jan 2006"), "date"},
		{"@today-7", "Today - 7 days", now.AddDate(0, 0, -7).Format("02 Jan 2006"), "date"},
		{"@today-14", "Today - 14 days", now.AddDate(0, 0, -14).Format("02 Jan 2006"), "date"},
		{"@today-21", "Today - 21 days", now.AddDate(0, 0, -21).Format("02 Jan 2006"), "date"},
		{"@today-30", "Today - 30 days", now.AddDate(0, 0, -30).Format("02 Jan 2006"), "date"},
		{"@this_month", "This month", now.Format(monthFmt), "month"},
		{"@this_month+1", "Month + 1", now.AddDate(0, 1, 0).Format(monthFmt), "month"},
		{"@this_month+3", "Month + 3", now.AddDate(0, 3, 0).Format(monthFmt), "month"},
		{"@this_month+9", "Month + 9", now.AddDate(0, 9, 0).Format(monthFmt), "month"},
		{"@this_month+12", "Month + 12", now.AddDate(0, 12, 0).Format(monthFmt), "month"},
		{"@this_month-1", "Month - 1", now.AddDate(0, -1, 0).Format(monthFmt), "month"},
		{"@this_month-3", "Month - 3", now.AddDate(0, -3, 0).Format(monthFmt), "month"},
		{"@this_month-9", "Month - 9", now.AddDate(0, -9, 0).Format(monthFmt), "month"},
		{"@this_month-12", "Month - 12", now.AddDate(0, -12, 0).Format(monthFmt), "month"},
		{"@this_year", "This year", fmt.Sprintf("%d", now.Year()), "year"},
		{"@this_year+1", "Year + 1", fmt.Sprintf("%d", now.Year()+1), "year"},
		{"@this_year+3", "Year + 3", fmt.Sprintf("%d", now.Year()+3), "year"},
		{"@this_year+5", "Year + 5", fmt.Sprintf("%d", now.Year()+5), "year"},
		{"@this_year-1", "Year - 1", fmt.Sprintf("%d", now.Year()-1), "year"},
		{"@this_year-3", "Year - 3", fmt.Sprintf("%d", now.Year()-3), "year"},
		{"@this_year-5", "Year - 5", fmt.Sprintf("%d", now.Year()-5), "year"},
	}
	for _, d := range dateFields {
		fields = append(fields, map[string]string{
			"key": d[0], "label": d[1], "example": d[2], "category": d[3],
		})
	}
	return map[string]interface{}{"success": true, "fields": fields}
}
