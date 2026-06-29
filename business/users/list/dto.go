package list

import "email-service-app/business/_cores/models"

// Input is the parsed request for the user roster list.
type Input struct {
	Search string
	Page   int
	Limit  int
}

// Output carries one page of users plus the unpaged total for pagination metadata.
type Output struct {
	Users []models.User
	Total int64
}
