package dispatch

import (
	"fmt"
	"strings"
	"time"
)

// ordinals indexes 1→"1st" … 30→"30th" (index 0 unused) for building the
// @<ordinal>param merge-token keys.
var ordinals = []string{"", "1st", "2nd", "3rd", "4th", "5th", "6th", "7th", "8th", "9th", "10th",
	"11th", "12th", "13th", "14th", "15th", "16th", "17th", "18th", "19th", "20th",
	"21st", "22nd", "23rd", "24th", "25th", "26th", "27th", "28th", "29th", "30th"}

// applyParams substitutes @1stparam … @30thparam (from the recipient map) and
// @today into text. Substitution runs in descending ordinal so a longer token is
// never partially clobbered by a shorter one.
func applyParams(text string, params map[string]interface{}) string {
	out := text
	for i := 30; i >= 1; i-- {
		key := fmt.Sprintf("@%sparam", ordinals[i])
		paramKey := fmt.Sprintf("%sparam", ordinals[i])
		if v, ok := params[paramKey]; ok {
			out = strings.ReplaceAll(out, key, fmt.Sprintf("%v", v))
		}
	}
	now := time.Now()
	out = strings.ReplaceAll(out, "@today", now.Format("02 Jan 2006"))
	return out
}
