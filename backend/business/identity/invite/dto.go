package invite

import domain "email-service-app/business/_cores/models"

// Input carries the invite form plus the authenticated actor's identity (only a
// super admin may grant super admin; ActorID becomes the new row's created_by).
type Input struct {
	Name         string
	Email        string
	TaxOffice    string
	Rank         string
	Unit         string
	IsHead       string
	IsSuperAdmin bool

	ActorID           string
	ActorIsSuperAdmin bool
}

// Output tells the transport which path ran. Reactivated → no data, a
// reactivation message; otherwise the freshly created User is returned as data.
type Output struct {
	Reactivated bool
	Email       string
	User        domain.User
}
