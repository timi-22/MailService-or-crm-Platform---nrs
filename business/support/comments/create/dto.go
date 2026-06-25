package create

import "email-service-app/business/_cores/models"

// Input is the parsed "post a comment" request. Author identity is resolved at
// the HTTP boundary and passed in, keeping the use-case pure.
type Input struct {
	TicketID   string
	Body       string
	IsInternal bool

	AuthorID   string
	AuthorName string
}

// Output carries the freshly persisted comment.
type Output struct {
	Comment models.TicketComment
}
