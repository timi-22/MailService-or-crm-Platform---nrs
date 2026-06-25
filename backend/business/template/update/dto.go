package update

import "email-service-app/business/_cores/models"

// Input carries a PARTIAL update — only the non-empty string fields and a
// non-nil Tags slice are applied, mirroring the original service.
type Input struct {
	ID           string
	Name         string
	Subject      string
	Body         string
	Scope        string
	Tags         []string
	IsSuperAdmin bool
}

type Output struct {
	Template models.EmailTemplate
}
