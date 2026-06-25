package list

import "email-service-app/business/_cores/models"

// Input is the parsed filter + pagination for the ticket board / list.
type Input struct {
	Status     string
	Priority   string
	Category   string
	Channel    string
	AssignedTo string
	ContactID  string
	Search     string
	Page       int
	Limit      int
}

// Output carries one page of tickets plus the total for pagination metadata.
type Output struct {
	Tickets []models.Ticket
	Total   int64
}
