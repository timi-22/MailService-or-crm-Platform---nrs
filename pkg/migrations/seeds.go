// pkg/migrations/seeds.go
package migrations

import (
	"fmt"
	"time"

	"email-service-app/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Seed inserts the super admin, system templates, and seed recipients.
// Safe to call on every startup — skips if the users table is already populated.
func Seed(db *gorm.DB) error {
	var count int64
	if err := db.Model(&models.User{}).Count(&count).Error; err != nil {
		return fmt.Errorf("[seed] count check: %w", err)
	}
	if count > 0 {
		fmt.Println("[seed] already seeded — skipping")
		return nil
	}

	fmt.Println("[seed] seeding database…")

	// ── Super admin ───────────────────────────────────────────────────────────
	// test.user@nrs.gov.ng  |  IsSuperAdmin=true
	admin := &models.User{
		BaseModel:    models.BaseModel{ID: uuid.New().String()},
		Name:         "TEST USER",
		Email:        "test.user@nrs.gov.ng",
		IRNumber:     "NRS-SA-001",
		Rank:         "Executive Chairman",
		IsHead:       "YES",
		Unit:         "Office of the Executive Chairman",
		TaxOffice:    "National Headquarters, Abuja",
		IsSuperAdmin: true,
	}
	if err := db.Create(admin).Error; err != nil {
		return fmt.Errorf("[seed] super admin: %w", err)
	}
	fmt.Printf("[seed] ✓ user  : %s  <%s>  is_superadmin=true\n", admin.Name, admin.Email)

	// ── System templates — exact bodies from mock dummyTemplates ──────────────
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
			Name:       "Custom Welcome",
			Subject:    "Welcome - @1stparam",
			Scope:      "personal",
			CreatedBy:  "AJANA OLAYIWOLA",
			UserID:     admin.ID,
			Body:       welcomeBody,
			Tags:       models.StringSlice{"welcome", "onboarding"},
			UsageCount: 0,
		},
	}

	for _, t := range templates {
		if err := db.Create(&t).Error; err != nil {
			fmt.Printf("[seed] template %q: %v\n", t.Name, err)
		} else {
			fmt.Printf("[seed] ✓ template: %-25s scope=%s\n", t.Name, t.Scope)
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

	for _, r := range recipients {
		if err := db.Create(&r).Error; err != nil {
			fmt.Printf("[seed] recipient %s: %v\n", r.Email, err)
		}
	}
	fmt.Printf("[seed] ✓ recipients: %d seeded\n", len(recipients))

	fmt.Println("[seed] ✓ done")
	return nil
}
