package setrole

import "email-service-app/business/_cores/models"

// Input identifies the target user and the admin flag to set. ActorID is the
// acting admin, used to block self-demotion.
type Input struct {
	ActorID      string
	UserID       string
	IsSuperAdmin bool
}

// Output carries the updated user.
type Output struct {
	User models.User
}
