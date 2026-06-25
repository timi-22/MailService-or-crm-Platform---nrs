package list

import "email-service-app/business/_cores/models"

// Input is the parsed request for the recently-contacted list. Scope is the
// caller's reachable-office set (from the auth claims), so the list spans the
// office's contacts within coverage rather than only the caller's own;
// Limit/Offset paginate.
type Input struct {
	Scope  models.OfficeScope
	Limit  int
	Offset int
}

// Output carries the page of recently-contacted rows, newest-contact first.
type Output struct {
	Contacts []models.RecentlyContacted
}
