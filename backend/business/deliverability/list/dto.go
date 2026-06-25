package list

import "email-service-app/business/_cores/models"

// Input is the parsed request for the deliverability ledger page: an optional search
// term (matches the email address OR the recipient id) plus the page window.
type Input struct {
	Search string
	Page   int
	Limit  int
}

// Output carries one page of ledger entries plus the total match count.
type Output struct {
	Entries []models.DeliverabilityEntry
	Total   int64
}
