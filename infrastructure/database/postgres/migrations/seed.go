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

// Seed inserts the super admin and the undeletable system templates. Safe to
// call on every boot — it no-ops once the users table is populated. The system
// templates are ALL scope="system" (created_by="SYSTEM", no owner): they are the
// fixed, non-deletable set the product guarantees; every other template is
// custom — shared org-wide, and deletable by anyone (capped per config). The template set is
// built by systemTemplates() so Seed and the RescopeAndRefreshTemplates
// pseudo-migration stay byte-identical.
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

	// ── System templates — fixed, non-deletable. Built by systemTemplates() so
	// this fresh-DB path and the RescopeAndRefreshTemplates pseudo-migration
	// (existing DBs) insert byte-identical content. ──
	now := time.Now()
	tpls := systemTemplates(now)
	for i := range tpls {
		if err := db.Create(&tpls[i]).Error; err != nil {
			return fmt.Errorf("seed template %q: %w", tpls[i].Name, err)
		}
	}

	// ── Mini-CRM seed: contacts, tickets, timeline ────────────────────────────
	if err := seedCRM(db, admin, now); err != nil {
		return err
	}

	return nil
}

// seedCRM populates the mini-CRM with a realistic, demo-ready book of business:
// a handful of taxpayer/business contacts owned by the super admin, a few support
// tickets across the lifecycle, and the matching timeline activities. All hangs
// off the admin seeded above.
func seedCRM(db *gorm.DB, admin *models.User, now time.Time) error {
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
			ContactType: domain.ContactTypeBusiness, Status: domain.ContactStatusActive,
			Source: "import", Summary: "Top-200 VAT remitter; quarterly reviews.",
			CreatedBy: admin.Name,
		},
		{
			BaseModel: models.BaseModel{ID: aliceID}, OwnerID: admin.ID,
			FullName: "ALICE CHEN GLOBAL LTD", Email: "alice.chen@enterprise.com", Phone: "+2348031234004",
			TIN: "45678901-0004", Company: "Alice Chen Global Ltd", Title: "Finance Controller",
			TaxOffice: "Port Harcourt", State: "Rivers", Address: "3 Trans Amadi, PH",
			ContactType: domain.ContactTypeBusiness, Status: domain.ContactStatusActive,
			Source: "manual", Summary: "Awaiting tax clearance certificate.",
			CreatedBy: admin.Name,
		},
		{
			BaseModel: models.BaseModel{ID: bobID}, OwnerID: admin.ID,
			FullName: "BOB WILSON TRADING", Email: "bob.wilson@company.ng", Phone: "+2348031234003",
			TIN: "34567890-0003", Company: "Bob Wilson Trading", Title: "Proprietor",
			TaxOffice: "Kano State", State: "Kano", Address: "7 Kano Road, Kano",
			ContactType: domain.ContactTypeTaxpayer, Status: domain.ContactStatusActive,
			Source: "manual", Summary: "Disputing 2024 assessment.",
			CreatedBy: admin.Name,
		},
		{
			BaseModel: models.BaseModel{ID: uuid.New().String()}, OwnerID: admin.ID,
			FullName: "JANE SMITH & CO", Email: "jane.smith@gmail.com", Phone: "+2348031234002",
			TIN: "23456789-0002", Company: "Jane Smith & Co", Title: "Partner",
			TaxOffice: "Abuja FCT", State: "FCT", Address: "45 Wuse Zone 4, Abuja",
			ContactType: domain.ContactTypeAgent, Status: domain.ContactStatusActive,
			Source: "import", Summary: "Registered tax agent for 30+ clients.",
			CreatedBy: admin.Name,
		},
		{
			BaseModel: models.BaseModel{ID: uuid.New().String()}, OwnerID: admin.ID,
			FullName: "EDWARD NWOSU HOLDINGS", Email: "edward.nwosu@bank.ng", Phone: "+2348031234007",
			TIN: "78901234-0007", Company: "Edward Nwosu Holdings", Title: "Group CFO",
			TaxOffice: "Enugu", State: "Enugu", Address: "5 Independence Layout, Enugu",
			ContactType: domain.ContactTypeBusiness, Status: domain.ContactStatusProspect,
			Source: "manual", Summary: "Onboarding new holding structure.",
			CreatedBy: admin.Name,
		},
	}
	for i := range contacts {
		if err := db.Create(&contacts[i]).Error; err != nil {
			return fmt.Errorf("seed contact %s: %w", contacts[i].FullName, err)
		}
	}

	// ── Consultants (locally-managed directory, the curated companion to the
	// synced taxpayer roll) ───────────────────────────────────────────────────
	consultants := []models.Consultant{
		{
			BaseModel: models.BaseModel{ID: uuid.New().String()}, OwnerID: admin.ID,
			FullName: "GRACE OKAFOR", Email: "grace.okafor@taxadvisors.ng", Phone: "+2348031235001",
			TIN: "C-1001", Firm: "Okafor Tax Advisors", Title: "Lead Consultant",
			TaxOffice: "Lagos Mainland", State: "Lagos", Address: "21 Marina, Lagos Island",
			Status: domain.ConsultantStatusActive, Source: domain.ConsultantSourceImport,
			Summary: "Files for 40+ SMEs across Lagos.", CreatedBy: admin.Name,
		},
		{
			BaseModel: models.BaseModel{ID: uuid.New().String()}, OwnerID: admin.ID,
			FullName: "IBRAHIM MUSA", Email: "ibrahim.musa@fiscalpartners.ng", Phone: "+2348031235002",
			TIN: "C-1002", Firm: "Fiscal Partners LLP", Title: "Managing Partner",
			TaxOffice: "Abuja FCT", State: "FCT", Address: "9 Wuse Zone 5, Abuja",
			Status: domain.ConsultantStatusActive, Source: domain.ConsultantSourceManual,
			Summary: "Registered practitioner; handles high-net-worth filings.", CreatedBy: admin.Name,
		},
	}
	for i := range consultants {
		if err := db.Create(&consultants[i]).Error; err != nil {
			return fmt.Errorf("seed consultant %s: %w", consultants[i].FullName, err)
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

// wrap renders one inner HTML fragment inside the shared NRS letterhead: a red
// rule, the service name header, the body block, and a "do not reply" footer.
// There is NO date anywhere in the chrome — the templates are date-free so a send
// never advertises a stale date. Kept deliberately simple (a single 600px table).
func wrap(inner string) string {
	return `<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"></head><body style="margin:0;padding:0;background:#f0f0f0;"><table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0" style="background:#f0f0f0;"><tr><td align="center" style="padding:24px 12px;"><table role="presentation" width="600" cellpadding="0" cellspacing="0" border="0" style="width:600px;max-width:600px;background:#ffffff;border-collapse:collapse;"><tr><td style="height:5px;background:#b91c1c;font-size:0;line-height:0;">&nbsp;</td></tr><tr><td style="padding:20px 32px 16px;background:#ffffff;border-bottom:1px solid #e5e7eb;font-family:Arial,Helvetica,sans-serif;"><p style="margin:0;font-size:15px;font-weight:700;color:#b91c1c;letter-spacing:0.04em;text-transform:uppercase;">Nigeria Revenue Service</p><p style="margin:3px 0 0;font-size:11px;color:#6b7280;">Office of the Executive Chairman</p></td></tr><tr><td style="padding:28px 32px;font-family:Arial,Helvetica,sans-serif;font-size:14px;color:#374151;line-height:1.7;">` + inner + `</td></tr><tr><td style="padding:14px 32px;background:#f9fafb;border-top:1px solid #e5e7eb;font-family:Arial,Helvetica,sans-serif;font-size:11px;color:#9ca3af;text-align:center;line-height:1.5;">This is an official communication from the Nigeria Revenue Service. Do not reply to this email.</td></tr><tr><td style="height:3px;background:#b91c1c;font-size:0;line-height:0;">&nbsp;</td></tr></table></td></tr></table></body></html>`
}

// signTaxController is the shared sign-off that resolves to the recipient's tax
// controller (@controller). signService signs in the service's name. Both keep the
// letters consistent without repeating markup.
const (
	signTaxController = `<p style="margin:24px 0 4px;">Yours faithfully,</p><p style="margin:0;font-weight:700;color:#111827;">@controller</p><p style="margin:2px 0 0;font-size:12px;color:#6b7280;">Tax Controller</p>`
	signService       = `<p style="margin:24px 0 4px;">Yours faithfully,</p><p style="margin:0;font-weight:700;color:#111827;">Nigeria Revenue Service</p>`
)

// Inner bodies for the six email letters. These are CUSTOMER-SERVICE outreach
// letters — reminders, greetings, and announcements. Transactional notices
// (assessment raised / payment received / clearance ready) are intentionally NOT
// here; the notification-service owns those. Each named token (@name … @controller)
// appears at most once across that template's subject+body, and no template carries a
// date token.
const (
	welcomeInner = `<p style="margin:0 0 16px;">Dear <strong>@name</strong>,</p>` +
		`<p style="margin:0 0 16px;">Welcome to the Nigeria Revenue Service. Your taxpayer account is now active.</p>` +
		`<p style="margin:0 0 16px;">For your records: your Tax ID is <strong>@taxid</strong>, your tax office is <strong>@office</strong> in <strong>@state</strong> State, and your registered email is <strong>@email</strong>.</p>` +
		`<p style="margin:0 0 16px;">You can now file returns and make payments through the NRS portal.</p>` +
		signService

	enquiryInner = `<p style="margin:0 0 16px;">Dear <strong>@name</strong>,</p>` +
		`<p style="margin:0 0 16px;">Thank you for contacting the Nigeria Revenue Service. We confirm that your enquiry has been received and logged with our <strong>@office</strong> office.</p>` +
		`<p style="margin:0 0 16px;">A member of our team will respond to you shortly. There is no need to send a repeat enquiry.</p>` +
		signTaxController

	citReminderInner = `<p style="margin:0 0 16px;">Dear <strong>@name</strong>,</p>` +
		`<p style="margin:0 0 16px;">This is a friendly reminder that your Companies Income Tax (CIT) return for the current year of assessment is due for filing.</p>` +
		`<p style="margin:0 0 16px;">Kindly file your return and settle any liability through the NRS portal before your due date to avoid late-filing penalties. Your exact due date is shown on your portal dashboard.</p>` +
		`<p style="margin:0 0 16px;">For assistance, please contact your <strong>@office</strong> tax office.</p>` +
		signTaxController

	christmasInner = `<p style="margin:0 0 16px;">Dear <strong>@name</strong>,</p>` +
		`<p style="margin:0 0 16px;">As the year draws to a close, the Nigeria Revenue Service thanks you for your support and continued tax compliance throughout the year.</p>` +
		`<p style="margin:0 0 16px;">We wish you and your loved ones a Merry Christmas and a prosperous, fulfilling New Year.</p>` +
		signService

	taxLawInner = `<p style="margin:0 0 16px;">Dear <strong>@name</strong>,</p>` +
		`<p style="margin:0 0 16px;">We wish to inform you of recent changes to Nigeria's tax laws that may affect how you file and pay your taxes.</p>` +
		`<p style="margin:0 0 16px;">A summary of the changes and what they mean for you is available on the NRS portal. We encourage you to review it and update your records accordingly.</p>` +
		`<p style="margin:0 0 16px;">If you have any questions, please reach out to your <strong>@office</strong> tax office.</p>` +
		signTaxController

	newSystemInner = `<p style="margin:0 0 16px;">Dear <strong>@name</strong>,</p>` +
		`<p style="margin:0 0 16px;">We are pleased to introduce a new taxpayer-facing system that makes it easier to file returns, make payments, and track your tax records online.</p>` +
		`<p style="margin:0 0 16px;">Your account has already been set up using Tax ID <strong>@taxid</strong> and your registered email <strong>@email</strong>. Simply visit the NRS portal to get started.</p>` +
		`<p style="margin:0 0 16px;">We look forward to serving you better.</p>` +
		signService
)

// systemTemplates builds the full set of seeded system templates: six HTML email
// letters plus one SMS reminder and one RCS welcome card. These are CUSTOMER-SERVICE
// outreach pieces (welcome, enquiry ack, CIT filing reminder, tax-law update, new-
// system announcement, season's greetings) — transactional notices live in the
// notification-service, not here. All are scope="system" / created_by="SYSTEM" (no
// owner) — the fixed, non-deletable set the product guarantees. Reused by both Seed
// (fresh DB) and the RescopeAndRefreshTemplates pseudo-migration (existing DBs) so the
// two paths can never drift. The CreatedAt offsets are now-relative purely so the list
// view shows a believable spread.
func systemTemplates(now time.Time) []models.EmailTemplate {
	email := func(name, subject, inner string, created, updated time.Duration, tags ...string) models.EmailTemplate {
		return models.EmailTemplate{
			BaseModel:  models.BaseModel{ID: uuid.New().String(), CreatedAt: now.Add(created), UpdatedAt: now.Add(updated)},
			Name:       name,
			Subject:    subject,
			Scope:      "system",
			Channel:    domain.ChannelEmail.String(),
			CreatedBy:  "SYSTEM",
			Body:       wrap(inner),
			Tags:       models.StringSlice(tags),
			UsageCount: 0,
		}
	}

	out := []models.EmailTemplate{
		email("Welcome", "Welcome to the Nigeria Revenue Service", welcomeInner, -90*24*time.Hour, -10*24*time.Hour, "welcome", "onboarding"),
		email("Enquiry Acknowledgement", "We have received your enquiry — Tax ID @taxid", enquiryInner, -60*24*time.Hour, -5*24*time.Hour, "enquiry", "support"),
		email("CIT Filing Reminder", "Reminder: your Companies Income Tax return is due — Tax ID @taxid", citReminderInner, -45*24*time.Hour, -4*24*time.Hour, "reminder", "cit", "filing"),
		email("Tax Law Update", "Important update: changes to Nigeria's tax laws", taxLawInner, -30*24*time.Hour, -3*24*time.Hour, "update", "tax-law"),
		email("New System Announcement", "Introducing a new way to manage your taxes", newSystemInner, -21*24*time.Hour, -2*24*time.Hour, "announcement", "portal"),
		email("Season's Greetings", "Season's Greetings from the Nigeria Revenue Service", christmasInner, -7*24*time.Hour, -1*24*time.Hour, "greetings", "festive"),
	}

	// SMS reminder — plain text, no subject. Tokens @name, @taxid only.
	out = append(out, models.EmailTemplate{
		BaseModel: models.BaseModel{ID: uuid.New().String(), CreatedAt: now.Add(-20 * 24 * time.Hour), UpdatedAt: now.Add(-3 * 24 * time.Hour)},
		Name:      "Payment Reminder (SMS)",
		Subject:   "", // SMS has no subject
		Scope:     "system",
		Channel:   domain.ChannelSMS.String(),
		CreatedBy: "SYSTEM",
		Body:      "NRS: Dear @name, our records show an outstanding tax payment on Tax ID @taxid. Kindly pay at any approved bank or through the NRS portal. Do not reply.",
		Tags:      models.StringSlice{"reminder", "sms"},
	})

	// RCS welcome rich card — built through the mapper so the typed card marshals
	// into rcs_body exactly as the runtime persists it.
	out = append(out, mappers.TemplateToPersistence(domain.EmailTemplate{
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
				Description: "Hello @name, your taxpayer profile (TIN @taxid) is now active. Manage filings and payments from the NRS portal.",
				Media:       &domain.RCSMedia{URL: "https://nrs.gov.ng/assets/rcs-welcome.png", Height: domain.RCSMediaTall, AltText: "NRS welcome banner"},
				Suggestions: []domain.RCSSuggestion{
					{Type: domain.RCSSuggestionAction, Text: "Open Portal", PostbackData: "open_portal", Action: &domain.RCSAction{Kind: domain.RCSActionOpenURL, URL: "https://portal.nrs.gov.ng", Label: "Open Portal"}},
					{Type: domain.RCSSuggestionAction, Text: "Call Support", PostbackData: "call_support", Action: &domain.RCSAction{Kind: domain.RCSActionDial, PhoneNumber: "+2349000000000", Label: "Call Support"}},
					{Type: domain.RCSSuggestionReply, Text: "Get started", PostbackData: "get_started"},
				},
			},
		},
	}))

	return out
}
