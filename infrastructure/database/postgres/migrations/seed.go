package migrations

import (
	"fmt"

	"email-service-app/infrastructure/database/postgres/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Seed plants the starting user roster and nothing else. It is safe on every boot:
// it no-ops once the users table is populated.
//
// Sign-in is SSO (WSO2): the IdP returns the user's email, and the app looks that
// email up here. Only pre-registered officers may use the tool, so this roster is
// the allow-list — an email that isn't here is denied. Two officers are seeded as
// admins (IR ir11111 / ir29637, IsSuperAdmin=true); the rest are ordinary users.
//
// There is deliberately NO default sender and NO demo campaigns: senders start
// empty, so an admin must add an Email·SMTP sender and mark it default before any
// campaign can be sent. The tool starts clean.
func Seed(db *gorm.DB) error {
	var count int64
	if err := db.Model(&models.User{}).Count(&count).Error; err != nil {
		return fmt.Errorf("seed count check: %w", err)
	}
	if count > 0 {
		return nil // already seeded
	}

	users := []models.User{
		newOfficer("ir11111", "Ngozi Okonkwo", "ngozi.okonkwo@nrs.gov.ng", true),
		newOfficer("ir29637", "Tunde Bakare", "tunde.bakare@nrs.gov.ng", true),
		newOfficer("ir40001", "Amaka Obi", "amaka.obi@nrs.gov.ng", false),
		newOfficer("ir40002", "Bello Sani", "bello.sani@nrs.gov.ng", false),
		newOfficer("ir40003", "Chidi Eze", "chidi.eze@nrs.gov.ng", false),
	}
	for i := range users {
		if err := db.Create(&users[i]).Error; err != nil {
			return fmt.Errorf("seed user %s: %w", users[i].IRNumber, err)
		}
	}
	return nil
}

// newOfficer builds one seeded user. The two admins carry IsSuperAdmin; everyone
// else is an ordinary user.
func newOfficer(ir, name, email string, admin bool) models.User {
	isHead := "NO"
	rank := "Tax Officer"
	if admin {
		isHead = "YES"
		rank = "Assistant Director"
	}
	return models.User{
		BaseModel:    models.BaseModel{ID: uuid.New().String()},
		Name:         name,
		Email:        email,
		IRNumber:     ir,
		Rank:         rank,
		IsHead:       isHead,
		Unit:         "Taxpayer Services",
		TaxOffice:    "National Headquarters, Abuja",
		IsSuperAdmin: admin,
	}
}
