package add

import "email-service-app/business/_cores/models"

// Input is the admin's submission for registering a user. ActorID is the creating
// admin, stamped as CreatedBy. Office identity is no longer set here — it arrives
// from SSO at first sign-in — so the roster form carries only name, email, IR
// number, unit and the admin flag.
type Input struct {
	ActorID      string
	Name         string
	Email        string
	IRNumber     string
	Unit         string
	IsSuperAdmin bool
}

// Output carries the saved user (with the minted id/timestamps).
type Output struct {
	User models.User
}
