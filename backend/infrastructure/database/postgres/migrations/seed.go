package migrations

import (
	"fmt"
	"time"

	domain "email-service-app/business/_cores/models"
	"email-service-app/infrastructure/database/postgres/mappers"
	"email-service-app/infrastructure/database/postgres/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Seed inserts the super admin, the three undeletable system templates, and the
// seed recipients. Safe to call on every boot — it no-ops once the users table is
// populated. The three templates are ALL scope="system" (created_by="SYSTEM",
// no owner): they are the fixed, non-deletable set the product guarantees; every
// other template is user-created, owned, and deletable (capped per config).
func Seed(db *gorm.DB) error {
	var count int64
	if err := db.Model(&models.User{}).Count(&count).Error; err != nil {
		return fmt.Errorf("seed count check: %w", err)
	}
	if count > 0 {
		return nil // already seeded
	}

	// ── Super admin ───────────────────────────────────────────────────────────
	// office_id 2 / NATIONAL coverage matches a seeded config_allowed_officeids row,
	// so the dev/test-user sign-in clears the office gate and sees every office's
	// taxpayers.
	admin := &models.User{
		BaseModel:      models.BaseModel{ID: uuid.New().String()},
		Name:           "TEST USER",
		Email:          "test.user@nrs.gov.ng",
		IRNumber:       "NRS-SA-001",
		Rank:           "Executive Chairman",
		IsHead:         "YES",
		Unit:           "Office of the Executive Chairman",
		TaxOffice:      "National Headquarters, Abuja",
		OfficeID:       2,
		OfficeName:     "National Headquarters, Abuja",
		OfficeCoverage: "NATIONAL",
		IsSuperAdmin:   true,
	}
	if err := db.Create(admin).Error; err != nil {
		return fmt.Errorf("seed super admin: %w", err)
	}

	// ── The three system templates — fixed, non-deletable, exact mock bodies ──
	now := time.Now()

	assessmentBody := `<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Assessment Notice</title></head><body style="margin:0;padding:0;background:#f0f0f0;"><table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0" style="background:#f0f0f0;"><tr><td align="center" style="padding:24px 12px;"><table role="presentation" width="600" cellpadding="0" cellspacing="0" border="0" style="width:600px;max-width:600px;background:#ffffff;border-collapse:collapse;"><tr><td style="height:5px;background:#b91c1c;font-size:0;line-height:0;">&nbsp;</td></tr><tr><td style="padding:20px 32px 16px;background:#ffffff;border-bottom:1px solid #e5e7eb;"><table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0"><tr><td style="font-family:Arial,Helvetica,sans-serif;"><p style="margin:0;font-size:15px;font-weight:700;color:#b91c1c;letter-spacing:0.04em;text-transform:uppercase;">Nigeria Revenue Service</p><p style="margin:3px 0 0;font-size:11px;color:#6b7280;">Office of the Executive Chairman</p></td><td style="text-align:right;vertical-align:middle;white-space:nowrap;font-family:Arial,Helvetica,sans-serif;font-size:11px;color:#9ca3af;">Date: @today</td></tr></table></td></tr><tr><td style="padding:32px 32px 8px;font-family:Arial,Helvetica,sans-serif;font-size:14px;color:#374151;line-height:1.7;"><p style="margin:0 0 16px;">Dear <strong>@1stparam</strong>,</p><p style="margin:0 0 16px;">This is formal notification of your assessment for the period of <strong>@5thparam</strong>. Your taxpayer ID is <strong>@2ndparam</strong>.</p></td></tr><tr><td style="padding:0 32px 16px;"><table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0"><tr><td style="padding:16px 20px;background:#fef2f2;border-left:4px solid #b91c1c;font-family:Arial,Helvetica,sans-serif;"><p style="margin:0 0 6px;font-size:13px;font-weight:700;color:#991b1b;">Assessment Details</p><p style="margin:0;font-size:13px;color:#374151;">Please report to <strong>@3rdparam</strong> by <strong>@today+14</strong>.</p></td></tr></table></td></tr><tr><td style="padding:0 32px 8px;font-family:Arial,Helvetica,sans-serif;font-size:14px;color:#374151;line-height:1.7;"><p style="margin:0 0 16px;">Your registered address: <strong>@4thparam</strong>.</p></td></tr><tr><td style="padding:0 32px 28px;font-family:Arial,Helvetica,sans-serif;font-size:14px;color:#374151;line-height:1.6;"><p style="margin:0 0 4px;">Yours faithfully,</p><p style="margin:0;font-size:14px;font-weight:700;color:#111827;">Nigeria Revenue Service</p></td></tr><tr><td style="padding:14px 32px;background:#f9fafb;border-top:1px solid #e5e7eb;font-family:Arial,Helvetica,sans-serif;font-size:11px;color:#9ca3af;text-align:center;line-height:1.5;">This is an official communication. Do not reply to this email.</td></tr><tr><td style="height:3px;background:#b91c1c;font-size:0;line-height:0;">&nbsp;</td></tr></table></td></tr></table></body></html>`

	paymentBody := `<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Payment Confirmation</title></head><body style="margin:0;padding:0;background:#f0f0f0;"><table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0" style="background:#f0f0f0;"><tr><td align="center" style="padding:24px 12px;"><table role="presentation" width="600" cellpadding="0" cellspacing="0" border="0" style="width:600px;max-width:600px;background:#ffffff;border-collapse:collapse;"><tr><td style="height:5px;background:#b91c1c;font-size:0;line-height:0;">&nbsp;</td></tr><tr><td style="padding:20px 32px 16px;background:#ffffff;border-bottom:1px solid #e5e7eb;"><table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0"><tr><td style="font-family:Arial,Helvetica,sans-serif;"><p style="margin:0;font-size:15px;font-weight:700;color:#b91c1c;letter-spacing:0.04em;text-transform:uppercase;">Nigeria Revenue Service</p><p style="margin:3px 0 0;font-size:11px;color:#6b7280;">Office of the Executive Chairman</p></td><td style="text-align:right;vertical-align:middle;white-space:nowrap;font-family:Arial,Helvetica,sans-serif;font-size:11px;color:#9ca3af;">Date: @today</td></tr></table></td></tr><tr><td style="padding:32px 32px 8px;font-family:Arial,Helvetica,sans-serif;font-size:14px;color:#374151;line-height:1.7;"><p style="margin:0 0 8px;">Hello, <strong>@1stparam</strong></p><p style="margin:0 0 20px;color:#4b5563;">We have successfully received and processed your payment.</p></td></tr><tr><td style="padding:0 32px 24px;"><table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0" style="background:#f9fafb;"><tr><td style="padding:20px 24px;font-family:Arial,Helvetica,sans-serif;"><table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0"><tr><td style="padding:7px 0;font-size:12px;color:#6b7280;border-bottom:1px solid #eeeeee;">Taxpayer ID</td><td style="padding:7px 0;font-size:13px;font-weight:700;color:#111827;text-align:right;border-bottom:1px solid #eeeeee;">@2ndparam</td></tr><tr><td style="padding:7px 0;font-size:12px;color:#6b7280;border-bottom:1px solid #eeeeee;">Tax Office</td><td style="padding:7px 0;font-size:13px;font-weight:700;color:#111827;text-align:right;border-bottom:1px solid #eeeeee;">@3rdparam</td></tr><tr><td style="padding:7px 0;font-size:12px;color:#6b7280;border-bottom:1px solid #eeeeee;">Date</td><td style="padding:7px 0;font-size:13px;font-weight:700;color:#111827;text-align:right;border-bottom:1px solid #eeeeee;">@today</td></tr><tr><td style="padding:7px 0;font-size:12px;color:#6b7280;">Assessment Period</td><td style="padding:7px 0;font-size:13px;font-weight:700;color:#111827;text-align:right;">@5thparam</td></tr></table></td></tr></table></td></tr><tr><td style="padding:0 32px 28px;font-family:Arial,Helvetica,sans-serif;font-size:14px;color:#374151;line-height:1.6;"><p style="margin:0 0 4px;">Yours faithfully,</p><p style="margin:0;font-size:14px;font-weight:700;color:#111827;">Nigeria Revenue Service</p></td></tr><tr><td style="padding:14px 32px;background:#f9fafb;border-top:1px solid #e5e7eb;font-family:Arial,Helvetica,sans-serif;font-size:11px;color:#9ca3af;text-align:center;line-height:1.5;">This is an automated payment receipt. Please retain for your records.</td></tr><tr><td style="height:3px;background:#b91c1c;font-size:0;line-height:0;">&nbsp;</td></tr></table></td></tr></table></body></html>`

	welcomeBody := `<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Welcome</title></head><body style="margin:0;padding:0;background:#f0f0f0;"><table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0" style="background:#f0f0f0;"><tr><td align="center" style="padding:24px 12px;"><table role="presentation" width="600" cellpadding="0" cellspacing="0" border="0" style="width:600px;max-width:600px;background:#ffffff;border-collapse:collapse;"><tr><td style="height:5px;background:#b91c1c;font-size:0;line-height:0;">&nbsp;</td></tr><tr><td style="padding:20px 32px 16px;background:#ffffff;border-bottom:1px solid #e5e7eb;"><table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0"><tr><td style="font-family:Arial,Helvetica,sans-serif;"><p style="margin:0;font-size:15px;font-weight:700;color:#b91c1c;letter-spacing:0.04em;text-transform:uppercase;">Nigeria Revenue Service</p><p style="margin:3px 0 0;font-size:11px;color:#6b7280;">Office of the Executive Chairman</p></td><td style="text-align:right;vertical-align:middle;white-space:nowrap;font-family:Arial,Helvetica,sans-serif;font-size:11px;color:#9ca3af;">Date: @today</td></tr></table></td></tr><tr><td style="padding:32px 32px 8px;font-family:Arial,Helvetica,sans-serif;font-size:14px;color:#374151;line-height:1.7;"><p style="margin:0 0 16px;">Dear <strong>@1stparam</strong>,</p><p style="margin:0 0 16px;">Your taxpayer ID is <strong>@2ndparam</strong> and your registered tax office is <strong>@3rdparam</strong>.</p><p style="margin:0 0 16px;">Welcome to the Nigeria Revenue Service portal. Your account is now active.</p></td></tr><tr><td style="padding:0 32px 28px;font-family:Arial,Helvetica,sans-serif;font-size:14px;color:#374151;line-height:1.6;"><p style="margin:0 0 4px;">Yours faithfully,</p><p style="margin:0;font-size:14px;font-weight:700;color:#111827;">Nigeria Revenue Service</p></td></tr><tr><td style="padding:14px 32px;background:#f9fafb;border-top:1px solid #e5e7eb;font-family:Arial,Helvetica,sans-serif;font-size:11px;color:#9ca3af;text-align:center;line-height:1.5;">This is an official communication from the Nigeria Revenue Service. Do not reply to this email.</td></tr><tr><td style="height:3px;background:#b91c1c;font-size:0;line-height:0;">&nbsp;</td></tr></table></td></tr></table></body></html>`

	templates := []models.EmailTemplate{
		{
			BaseModel:  models.BaseModel{ID: uuid.New().String(), CreatedAt: now.Add(-90 * 24 * time.Hour), UpdatedAt: now.Add(-10 * 24 * time.Hour)},
			Name:       "Assessment Notice",
			Subject:    "Assessment Notice - @1stparam (ID: @2ndparam)",
			Scope:      "system",
			CreatedBy:  "SYSTEM",
			Body:       assessmentBody,
			Tags:       models.StringSlice{"assessment", "official", "notice"},
			UsageCount: 0,
		},
		{
			BaseModel:  models.BaseModel{ID: uuid.New().String(), CreatedAt: now.Add(-60 * 24 * time.Hour), UpdatedAt: now.Add(-5 * 24 * time.Hour)},
			Name:       "Payment Confirmation",
			Subject:    "Payment Confirmation - @1stparam | @today",
			Scope:      "system",
			CreatedBy:  "SYSTEM",
			Body:       paymentBody,
			Tags:       models.StringSlice{"payment", "confirmation", "receipt"},
			UsageCount: 0,
		},
		{
			BaseModel:  models.BaseModel{ID: uuid.New().String(), CreatedAt: now.Add(-7 * 24 * time.Hour), UpdatedAt: now.Add(-1 * 24 * time.Hour)},
			Name:       "Welcome",
			Subject:    "Welcome - @1stparam",
			Scope:      "system",
			CreatedBy:  "SYSTEM",
			Body:       welcomeBody,
			Tags:       models.StringSlice{"welcome", "onboarding"},
			UsageCount: 0,
		},
	}
	for i := range templates {
		if err := db.Create(&templates[i]).Error; err != nil {
			return fmt.Errorf("seed template %q: %w", templates[i].Name, err)
		}
	}

	// ── Recipients — exact mock dummyRecipients ───────────────────────────────
	recipients := []models.Recipient{
		{BaseModel: models.BaseModel{ID: uuid.New().String()}, Email: "john.doe@example.com",
			Params: models.JSONB{"1stparam": "JOHN DOE ENTERPRISES LTD", "2ndparam": "12345678-0001", "3rdparam": "Lagos Mainland", "4thparam": "12 Broad St, Lagos Island", "5thparam": "January 2025"}},
		{BaseModel: models.BaseModel{ID: uuid.New().String()}, Email: "jane.smith@gmail.com",
			Params: models.JSONB{"1stparam": "JANE SMITH & CO", "2ndparam": "23456789-0002", "3rdparam": "Abuja FCT", "4thparam": "45 Wuse Zone 4, Abuja", "5thparam": "February 2025"}},
		{BaseModel: models.BaseModel{ID: uuid.New().String()}, Email: "bob.wilson@company.ng",
			Params: models.JSONB{"1stparam": "BOB WILSON TRADING", "2ndparam": "34567890-0003", "3rdparam": "Kano State", "4thparam": "7 Kano Road, Kano", "5thparam": "March 2025"}},
		{BaseModel: models.BaseModel{ID: uuid.New().String()}, Email: "alice.chen@enterprise.com",
			Params: models.JSONB{"1stparam": "ALICE CHEN GLOBAL LTD", "2ndparam": "45678901-0004", "3rdparam": "Port Harcourt", "4thparam": "3 Trans Amadi, PH", "5thparam": "April 2025"}},
		{BaseModel: models.BaseModel{ID: uuid.New().String()}, Email: "charlie.brown@consulting.ng",
			Params: models.JSONB{"1stparam": "CHARLIE BROWN CONSULT", "2ndparam": "56789012-0005", "3rdparam": "Ibadan", "4thparam": "22 Ring Road, Ibadan", "5thparam": "May 2025"}},
		{BaseModel: models.BaseModel{ID: uuid.New().String()}, Email: "diana.adeyemi@lawfirm.com",
			Params: models.JSONB{"1stparam": "DIANA ADEYEMI CHAMBERS", "2ndparam": "67890123-0006", "3rdparam": "Lagos Island", "4thparam": "10 Marina Street, Lagos Island", "5thparam": "June 2025"}},
		{BaseModel: models.BaseModel{ID: uuid.New().String()}, Email: "edward.nwosu@bank.ng",
			Params: models.JSONB{"1stparam": "EDWARD NWOSU HOLDINGS", "2ndparam": "78901234-0007", "3rdparam": "Enugu", "4thparam": "5 Independence Layout, Enugu", "5thparam": "July 2025"}},
		{BaseModel: models.BaseModel{ID: uuid.New().String()}, Email: "fiona.ade@audit.ng",
			Params: models.JSONB{"1stparam": "FIONA ADE VENTURES", "2ndparam": "89012345-0008", "3rdparam": "Lagos Mainland", "4thparam": "33 Apapa Road, Lagos", "5thparam": "August 2025"}},
		{BaseModel: models.BaseModel{ID: uuid.New().String()}, Email: "george.musa@tech.com",
			Params: models.JSONB{"1stparam": "GEORGE MUSA TECH LTD", "2ndparam": "90123456-0009", "3rdparam": "Abuja FCT", "4thparam": "18 Garki District, Abuja", "5thparam": "September 2025"}},
		{BaseModel: models.BaseModel{ID: uuid.New().String()}, Email: "helen.obi@services.ng",
			Params: models.JSONB{"1stparam": "HELEN OBI SERVICES", "2ndparam": "01234567-0010", "3rdparam": "Anambra", "4thparam": "9 Awka Road, Onitsha", "5thparam": "October 2025"}},
		{BaseModel: models.BaseModel{ID: uuid.New().String()}, Email: "ibrahim.bello@trade.ng",
			Params: models.JSONB{"1stparam": "IBRAHIM BELLO TRADING CO", "2ndparam": "11223344-0011", "3rdparam": "Kano State", "4thparam": "40 Bompai Road, Kano", "5thparam": "November 2025"}},
		{BaseModel: models.BaseModel{ID: uuid.New().String()}, Email: "joy.amara@logistics.com",
			Params: models.JSONB{"1stparam": "JOY AMARA LOGISTICS LTD", "2ndparam": "22334455-0012", "3rdparam": "Rivers State", "4thparam": "15 Aba Road, Port Harcourt", "5thparam": "December 2025"}},
		{BaseModel: models.BaseModel{ID: uuid.New().String()}, Email: "kemal.yusuf@imports.ng",
			Params: models.JSONB{"1stparam": "KEMAL YUSUF IMPORTS", "2ndparam": "33445566-0013", "3rdparam": "Sokoto", "4thparam": "3 Sultan Road, Sokoto", "5thparam": "January 2025"}},
		{BaseModel: models.BaseModel{ID: uuid.New().String()}, Email: "lara.ojo@fashion.com",
			Params: models.JSONB{"1stparam": "LARA OJO FASHION HOUSE", "2ndparam": "44556677-0014", "3rdparam": "Lagos Island", "4thparam": "7 Balogun Market, Lagos Island", "5thparam": "February 2025"}},
		{BaseModel: models.BaseModel{ID: uuid.New().String()}, Email: "mike.okonkwo@constructs.ng",
			Params: models.JSONB{"1stparam": "MIKE OKONKWO CONSTRUCTS", "2ndparam": "55667788-0015", "3rdparam": "Abuja FCT", "4thparam": "22 Jabi District, Abuja", "5thparam": "March 2025"}},
	}
	for i := range recipients {
		if err := db.Create(&recipients[i]).Error; err != nil {
			return fmt.Errorf("seed recipient %s: %w", recipients[i].Email, err)
		}
	}

	// ── Mini-CRM seed: tags, contacts, tickets, timeline ──────────────────────
	if err := seedCRM(db, admin, now); err != nil {
		return err
	}

	// ── Multi-channel system templates (SMS text + RCS rich card) ─────────────
	if err := seedChannelTemplates(db, now); err != nil {
		return err
	}

	return nil
}

// seedCRM populates the mini-CRM with a realistic, demo-ready book of business:
// a colour-coded tag catalogue, a handful of taxpayer/business contacts owned by
// the super admin, a few support tickets across the lifecycle, and the matching
// timeline activities. All hangs off the admin seeded above.
func seedCRM(db *gorm.DB, admin *models.User, now time.Time) error {
	// ── Tag catalogue ─────────────────────────────────────────────────────────
	tags := []models.Tag{
		{BaseModel: models.BaseModel{ID: uuid.New().String()}, Name: "VAT", Color: "#b91c1c", Description: "VAT-registered taxpayer", OwnerID: "", UsageCount: 3},
		{BaseModel: models.BaseModel{ID: uuid.New().String()}, Name: "Large Taxpayer", Color: "#1d4ed8", Description: "Large Taxpayer Office", OwnerID: "", UsageCount: 2},
		{BaseModel: models.BaseModel{ID: uuid.New().String()}, Name: "Defaulter", Color: "#92400e", Description: "Has outstanding obligations", OwnerID: "", UsageCount: 1},
		{BaseModel: models.BaseModel{ID: uuid.New().String()}, Name: "PAYE", Color: "#047857", Description: "Pay-As-You-Earn employer", OwnerID: "", UsageCount: 1},
		{BaseModel: models.BaseModel{ID: uuid.New().String()}, Name: "Priority", Color: "#7c3aed", Description: "Priority handling", OwnerID: "", UsageCount: 1},
	}
	for i := range tags {
		if err := db.Create(&tags[i]).Error; err != nil {
			return fmt.Errorf("seed tag %s: %w", tags[i].Name, err)
		}
	}

	// ── Contacts (stable ids for the tickets/activities below) ────────────────
	johnID := uuid.New().String()
	aliceID := uuid.New().String()
	bobID := uuid.New().String()

	contacts := []models.Contact{
		{
			BaseModel: models.BaseModel{ID: johnID}, OwnerID: admin.ID,
			FullName: "JOHN DOE ENTERPRISES LTD", Email: "john.doe@example.com", Phone: "+2348031234001",
			TIN: "12345678-0001", Company: "John Doe Enterprises Ltd", Title: "Managing Director",
			TaxOffice: "Lagos Mainland", State: "Lagos", Address: "12 Broad St, Lagos Island",
			ContactType: domain.ContactTypeBusiness, Status: domain.ContactStatusActive, PreferredChannel: "email",
			Tags: models.StringSlice{"VAT", "Large Taxpayer"}, Source: "import", Summary: "Top-200 VAT remitter; quarterly reviews.",
			CreatedBy: admin.Name,
		},
		{
			BaseModel: models.BaseModel{ID: aliceID}, OwnerID: admin.ID,
			FullName: "ALICE CHEN GLOBAL LTD", Email: "alice.chen@enterprise.com", Phone: "+2348031234004",
			TIN: "45678901-0004", Company: "Alice Chen Global Ltd", Title: "Finance Controller",
			TaxOffice: "Port Harcourt", State: "Rivers", Address: "3 Trans Amadi, PH",
			ContactType: domain.ContactTypeBusiness, Status: domain.ContactStatusActive, PreferredChannel: "rcs",
			Tags: models.StringSlice{"Large Taxpayer", "Priority"}, Source: "manual", Summary: "Awaiting tax clearance certificate.",
			CreatedBy: admin.Name,
		},
		{
			BaseModel: models.BaseModel{ID: bobID}, OwnerID: admin.ID,
			FullName: "BOB WILSON TRADING", Email: "bob.wilson@company.ng", Phone: "+2348031234003",
			TIN: "34567890-0003", Company: "Bob Wilson Trading", Title: "Proprietor",
			TaxOffice: "Kano State", State: "Kano", Address: "7 Kano Road, Kano",
			ContactType: domain.ContactTypeTaxpayer, Status: domain.ContactStatusActive, PreferredChannel: "sms",
			Tags: models.StringSlice{"VAT", "Defaulter"}, Source: "manual", Summary: "Disputing 2024 assessment.",
			CreatedBy: admin.Name,
		},
		{
			BaseModel: models.BaseModel{ID: uuid.New().String()}, OwnerID: admin.ID,
			FullName: "JANE SMITH & CO", Email: "jane.smith@gmail.com", Phone: "+2348031234002",
			TIN: "23456789-0002", Company: "Jane Smith & Co", Title: "Partner",
			TaxOffice: "Abuja FCT", State: "FCT", Address: "45 Wuse Zone 4, Abuja",
			ContactType: domain.ContactTypeAgent, Status: domain.ContactStatusActive, PreferredChannel: "email",
			Tags: models.StringSlice{"PAYE"}, Source: "import", Summary: "Registered tax agent for 30+ clients.",
			CreatedBy: admin.Name,
		},
		{
			BaseModel: models.BaseModel{ID: uuid.New().String()}, OwnerID: admin.ID,
			FullName: "EDWARD NWOSU HOLDINGS", Email: "edward.nwosu@bank.ng", Phone: "+2348031234007",
			TIN: "78901234-0007", Company: "Edward Nwosu Holdings", Title: "Group CFO",
			TaxOffice: "Enugu", State: "Enugu", Address: "5 Independence Layout, Enugu",
			ContactType: domain.ContactTypeBusiness, Status: domain.ContactStatusProspect, PreferredChannel: "email",
			Tags: models.StringSlice{"VAT"}, Source: "manual", Summary: "Onboarding new holding structure.",
			CreatedBy: admin.Name,
		},
	}
	for i := range contacts {
		if err := db.Create(&contacts[i]).Error; err != nil {
			return fmt.Errorf("seed contact %s: %w", contacts[i].FullName, err)
		}
	}

	// ── Tickets across the lifecycle ──────────────────────────────────────────
	mkDue := func(start time.Time, priority string) time.Time {
		return start.Add(time.Duration(domain.SLAHoursForPriority(priority)) * time.Hour)
	}
	inProgressAt := now.Add(-6 * time.Hour)
	tickets := []models.Ticket{
		{
			BaseModel:   models.BaseModel{ID: uuid.New().String(), CreatedAt: now.Add(-2 * time.Hour)},
			ReferenceNo: "NRS-T-100001", ContactID: johnID, ContactName: "JOHN DOE ENTERPRISES LTD",
			ContactEmail: "john.doe@example.com", ContactPhone: "+2348031234001", TIN: "12345678-0001", TaxOffice: "Lagos Mainland",
			Subject: "VAT filing portal returns error 500", Description: "Taxpayer cannot submit the May VAT return; portal throws a server error at the final step.",
			Category: "Technical", Status: domain.TicketStatusOpen, Priority: domain.TicketPriorityHigh, Channel: "email",
			SLAStart: now.Add(-2 * time.Hour), SLADue: mkDue(now.Add(-2*time.Hour), domain.TicketPriorityHigh),
			CreatedBy: admin.IRNumber, CreatedByName: admin.Name,
		},
		{
			BaseModel:   models.BaseModel{ID: uuid.New().String(), CreatedAt: inProgressAt},
			ReferenceNo: "NRS-T-100002", ContactID: aliceID, ContactName: "ALICE CHEN GLOBAL LTD",
			ContactEmail: "alice.chen@enterprise.com", ContactPhone: "+2348031234004", TIN: "45678901-0004", TaxOffice: "Port Harcourt",
			Subject: "Request for Tax Clearance Certificate (2024)", Description: "Company requests a TCC for the 2024 year of assessment for a tender submission.",
			Category: "Request", Status: domain.TicketStatusInProgress, Priority: domain.TicketPriorityMedium, Channel: "portal",
			AssignedTo: admin.IRNumber, AssignedToName: admin.Name, AssignedBy: admin.IRNumber, AssignedAt: &inProgressAt,
			SLAStart: inProgressAt, SLADue: mkDue(inProgressAt, domain.TicketPriorityMedium),
			CreatedBy: admin.IRNumber, CreatedByName: admin.Name,
		},
		{
			BaseModel:   models.BaseModel{ID: uuid.New().String(), CreatedAt: now.Add(-30 * time.Minute)},
			ReferenceNo: "NRS-T-100003", ContactID: bobID, ContactName: "BOB WILSON TRADING",
			ContactEmail: "bob.wilson@company.ng", ContactPhone: "+2348031234003", TIN: "34567890-0003", TaxOffice: "Kano State",
			Subject: "Dispute on 2024 assessment amount", Description: "Taxpayer disputes the assessed VAT liability and requests a review with supporting invoices.",
			Category: "Complaint", Status: domain.TicketStatusOpen, Priority: domain.TicketPriorityUrgent, Channel: "phone",
			SLAStart: now.Add(-30 * time.Minute), SLADue: mkDue(now.Add(-30*time.Minute), domain.TicketPriorityUrgent),
			CreatedBy: admin.IRNumber, CreatedByName: admin.Name,
		},
	}
	for i := range tickets {
		if err := db.Create(&tickets[i]).Error; err != nil {
			return fmt.Errorf("seed ticket %s: %w", tickets[i].ReferenceNo, err)
		}
	}

	// ── Timeline activities ───────────────────────────────────────────────────
	activities := []models.Activity{
		{
			BaseModel: models.BaseModel{ID: uuid.New().String()}, ContactID: johnID,
			Type: domain.ActivityContactCreated, Title: "Contact created", Description: "Imported from the taxpayer register.",
			ActorID: admin.ID, ActorTag: admin.Name, OccurredAt: now.Add(-72 * time.Hour),
		},
		{
			BaseModel: models.BaseModel{ID: uuid.New().String()}, ContactID: johnID, TicketID: tickets[0].ID,
			Type: domain.ActivityTicketRaised, Title: "Ticket NRS-T-100001 raised", Description: "VAT filing portal returns error 500",
			Channel: "email", ActorID: admin.ID, ActorTag: admin.Name, OccurredAt: now.Add(-2 * time.Hour),
		},
		{
			BaseModel: models.BaseModel{ID: uuid.New().String()}, ContactID: aliceID, TicketID: tickets[1].ID,
			Type: domain.ActivityTicketUpdated, Title: "Ticket NRS-T-100002 assigned", Description: "Picked up by " + admin.Name,
			ActorID: admin.ID, ActorTag: admin.Name, OccurredAt: inProgressAt,
		},
	}
	for i := range activities {
		if err := db.Create(&activities[i]).Error; err != nil {
			return fmt.Errorf("seed activity %s: %w", activities[i].Type, err)
		}
	}

	return nil
}

// seedChannelTemplates adds two non-email system templates so the multi-channel
// composer has ready content: a plain-text SMS reminder and a structured RCS rich
// card. They are scope="system" but channel-scoped, so the existing email template
// list (filtered to channel="email") is unchanged.
func seedChannelTemplates(db *gorm.DB, now time.Time) error {
	smsTpl := models.EmailTemplate{
		BaseModel: models.BaseModel{ID: uuid.New().String(), CreatedAt: now.Add(-20 * 24 * time.Hour), UpdatedAt: now.Add(-3 * 24 * time.Hour)},
		Name:      "Payment Reminder (SMS)",
		Subject:   "", // SMS has no subject
		Scope:     "system",
		Channel:   domain.ChannelSMS.String(),
		CreatedBy: "SYSTEM",
		Body:      "NRS: Dear @1stparam, your tax payment for @5thparam is due. TIN @2ndparam. Pay at any approved bank or via the NRS portal. Do not reply.",
		Tags:      models.StringSlice{"reminder", "sms"},
	}
	if err := db.Create(&smsTpl).Error; err != nil {
		return fmt.Errorf("seed sms template: %w", err)
	}

	// Build the RCS template through the mapper so the typed rich card is marshalled
	// into rcs_body exactly as the runtime would persist it.
	rcsTpl := mappers.TemplateToPersistence(domain.EmailTemplate{
		BaseModel: domain.BaseModel{ID: uuid.New().String(), CreatedAt: now.Add(-14 * 24 * time.Hour), UpdatedAt: now.Add(-2 * 24 * time.Hour)},
		Name:      "Welcome (RCS Rich Card)",
		Scope:     "system",
		Channel:   domain.ChannelRCS.String(),
		CreatedBy: "SYSTEM",
		Tags:      []string{"welcome", "rcs"},
		RCSBody: &domain.RCSMessage{
			ContentType: domain.RCSRichCard,
			RichCard: &domain.RCSCard{
				Title:       "Welcome to the Nigeria Revenue Service",
				Description: "Hello @1stparam, your taxpayer profile (TIN @2ndparam) is now active. Manage filings and payments from the NRS portal.",
				Media:       &domain.RCSMedia{URL: "https://nrs.gov.ng/assets/rcs-welcome.png", Height: domain.RCSMediaTall, AltText: "NRS welcome banner"},
				Suggestions: []domain.RCSSuggestion{
					{Type: domain.RCSSuggestionAction, Text: "Open Portal", PostbackData: "open_portal", Action: &domain.RCSAction{Kind: domain.RCSActionOpenURL, URL: "https://portal.nrs.gov.ng", Label: "Open Portal"}},
					{Type: domain.RCSSuggestionAction, Text: "Call Support", PostbackData: "call_support", Action: &domain.RCSAction{Kind: domain.RCSActionDial, PhoneNumber: "+2349000000000", Label: "Call Support"}},
					{Type: domain.RCSSuggestionReply, Text: "Get started", PostbackData: "get_started"},
				},
			},
		},
	})
	if err := db.Create(&rcsTpl).Error; err != nil {
		return fmt.Errorf("seed rcs template: %w", err)
	}

	return nil
}
