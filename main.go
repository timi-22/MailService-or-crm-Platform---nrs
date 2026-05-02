package main

import (
	"bufio"
	"fmt"
	"log"
	"math"
	"math/rand"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

// ══════════════════════════════════════════════════════════════════════════════
// HELPERS
// ══════════════════════════════════════════════════════════════════════════════

func percent(num, denom int) float64 {
	if denom == 0 {
		return 0
	}
	return math.Round((float64(num)/float64(denom)*100)*100) / 100
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// isSuperAdmin — demo only. In production read from JWT/session.
func isSuperAdmin(c *fiber.Ctx) bool {
	return c.Get("X-Super-Admin") == "true" || c.Query("superadmin") == "true"
}

var ordinals = []string{"", "1st", "2nd", "3rd", "4th", "5th", "6th", "7th", "8th", "9th", "10th",
	"11th", "12th", "13th", "14th", "15th", "16th", "17th", "18th", "19th", "20th",
	"21st", "22nd", "23rd", "24th", "25th", "26th", "27th", "28th", "29th", "30th"}

// ══════════════════════════════════════════════════════════════════════════════
// RATE LIMITER — in-memory token-bucket per client IP
// ══════════════════════════════════════════════════════════════════════════════

type rateBucket struct {
	tokens    int
	lastReset time.Time
	mu        sync.Mutex
}

type rateLimiter struct {
	buckets map[string]*rateBucket
	mu      sync.RWMutex
	max     int
	window  time.Duration
	name    string
}

func newRateLimiter(name string, max int, window time.Duration) *rateLimiter {
	rl := &rateLimiter{
		buckets: make(map[string]*rateBucket),
		max:     max,
		window:  window,
		name:    name,
	}
	go func() {
		ticker := time.NewTicker(15 * time.Minute)
		for range ticker.C {
			rl.mu.Lock()
			for ip, b := range rl.buckets {
				b.mu.Lock()
				if time.Since(b.lastReset) > window*2 {
					delete(rl.buckets, ip)
				}
				b.mu.Unlock()
			}
			rl.mu.Unlock()
		}
	}()
	return rl
}

func (rl *rateLimiter) allow(ip string) (ok bool, remaining int, resetIn int) {
	rl.mu.Lock()
	b, exists := rl.buckets[ip]
	if !exists {
		b = &rateBucket{tokens: rl.max, lastReset: time.Now()}
		rl.buckets[ip] = b
	}
	rl.mu.Unlock()

	b.mu.Lock()
	defer b.mu.Unlock()

	now := time.Now()
	if now.Sub(b.lastReset) >= rl.window {
		b.tokens = rl.max
		b.lastReset = now
	}

	resetIn = int(rl.window.Seconds() - now.Sub(b.lastReset).Seconds())
	if b.tokens <= 0 {
		return false, 0, resetIn
	}
	b.tokens--
	return true, b.tokens, resetIn
}

func (rl *rateLimiter) middleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		ok, remaining, resetIn := rl.allow(c.IP())
		c.Set("X-RateLimit-Limit", strconv.Itoa(rl.max))
		c.Set("X-RateLimit-Remaining", strconv.Itoa(remaining))
		c.Set("X-RateLimit-Reset", strconv.Itoa(resetIn))
		c.Set("X-RateLimit-Policy", rl.name)
		if !ok {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"success":     false,
				"message":     fmt.Sprintf("Rate limit exceeded (%s). Retry in %ds.", rl.name, resetIn),
				"retry_after": resetIn,
			})
		}
		return c.Next()
	}
}

// ══════════════════════════════════════════════════════════════════════════════
// AUTH SESSION STORE
// Mutex-protected maps — Fiber serves each request in a goroutine;
// concurrent map access without locks causes a data race / panic.
// ══════════════════════════════════════════════════════════════════════════════

var pendingStates = map[string]bool{}

// ── Auth Middleware ────────────────────────────────────────────────────────────
// Reads Bearer token from Authorization header.
// Any non-empty token is accepted (dummy mode — "abcd" is always valid).
// API routes  → 401 JSON.
// Page routes → 303 to /login (303 is never cached by browsers, unlike 302).

func authMiddleware(c *fiber.Ctx) error {
	token := strings.TrimPrefix(c.Get("Authorization"), "Bearer ")
	if token == "" {
		token = c.Cookies("ms_access_token")
	}
	if token == "" {
		return denyAccess(c)
	}
	c.Locals("token", token)
	c.Locals("user_id", currentUser.ID)
	return c.Next()
}

func denyAccess(c *fiber.Ctx) error {
	if strings.HasPrefix(c.Path(), "/api/") {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"success": false,
			"message": "Unauthorised. Please sign in.",
		})
	}
	// 303 See Other — never cached by browsers, stops redirect loops
	c.Set("Cache-Control", "no-store")
	return c.Redirect("/login", fiber.StatusSeeOther)
}

// ══════════════════════════════════════════════════════════════════════════════
// AUTH MIDDLEWARE
// Reads Bearer token from Authorization header, falls back to ms_access_token
// cookie. Accepts hardcoded "abcd" (always valid, dev token) or any live
// session. API routes → 401 JSON. Page routes → 302 to /login.
// ══════════════════════════════════════════════════════════════════════════════

// ══════════════════════════════════════════════════════════════════════════════
// TEMPLATE STORE
// ══════════════════════════════════════════════════════════════════════════════

type Template struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	Subject    string    `json:"subject"`
	Scope      string    `json:"scope"`
	CreatedBy  string    `json:"created_by"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
	Body       string    `json:"body"`
	Tags       []string  `json:"tags"`
	UsageCount int       `json:"usage_count"`
}

var dummyTemplates = []Template{
	{
		ID: "tpl_sys_001", Name: "Assessment Notice",
		Subject: "Assessment Notice - @1stparam (ID: @2ndparam)",
		Scope:   "system", CreatedBy: "SYSTEM",
		CreatedAt: time.Now().Add(-90 * 24 * time.Hour),
		UpdatedAt: time.Now().Add(-10 * 24 * time.Hour),
		Tags:      []string{"assessment", "official", "notice"}, UsageCount: 342,
		Body: `<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Assessment Notice</title></head><body style="margin:0;padding:0;background:#f0f0f0;"><table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0" style="background:#f0f0f0;"><tr><td align="center" style="padding:24px 12px;"><table role="presentation" width="600" cellpadding="0" cellspacing="0" border="0" style="width:600px;max-width:600px;background:#ffffff;border-collapse:collapse;"><tr><td style="height:5px;background:#b91c1c;font-size:0;line-height:0;">&nbsp;</td></tr><tr><td style="padding:20px 32px 16px;background:#ffffff;border-bottom:1px solid #e5e7eb;"><table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0"><tr><td style="font-family:Arial,Helvetica,sans-serif;"><p style="margin:0;font-size:15px;font-weight:700;color:#b91c1c;letter-spacing:0.04em;text-transform:uppercase;">Nigeria Revenue Service</p><p style="margin:3px 0 0;font-size:11px;color:#6b7280;">Office of the Executive Chairman</p></td><td style="text-align:right;vertical-align:middle;white-space:nowrap;font-family:Arial,Helvetica,sans-serif;font-size:11px;color:#9ca3af;">Date: @today</td></tr></table></td></tr><tr><td style="padding:32px 32px 8px;font-family:Arial,Helvetica,sans-serif;font-size:14px;color:#374151;line-height:1.7;"><p style="margin:0 0 16px;">Dear <strong>@1stparam</strong>,</p><p style="margin:0 0 16px;">This is formal notification of your assessment for the period of <strong>@5thparam</strong>. Your taxpayer ID is <strong>@2ndparam</strong>.</p></td></tr><tr><td style="padding:0 32px 16px;"><table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0"><tr><td style="padding:16px 20px;background:#fef2f2;border-left:4px solid #b91c1c;font-family:Arial,Helvetica,sans-serif;"><p style="margin:0 0 6px;font-size:13px;font-weight:700;color:#991b1b;">Assessment Details</p><p style="margin:0;font-size:13px;color:#374151;">Please report to <strong>@3rdparam</strong> by <strong>@today+14</strong>.</p></td></tr></table></td></tr><tr><td style="padding:0 32px 8px;font-family:Arial,Helvetica,sans-serif;font-size:14px;color:#374151;line-height:1.7;"><p style="margin:0 0 16px;">Your registered address: <strong>@4thparam</strong>.</p></td></tr><tr><td style="padding:0 32px 28px;font-family:Arial,Helvetica,sans-serif;font-size:14px;color:#374151;line-height:1.6;"><p style="margin:0 0 4px;">Yours faithfully,</p><p style="margin:0;font-size:14px;font-weight:700;color:#111827;">Nigeria Revenue Service</p></td></tr><tr><td style="padding:14px 32px;background:#f9fafb;border-top:1px solid #e5e7eb;font-family:Arial,Helvetica,sans-serif;font-size:11px;color:#9ca3af;text-align:center;line-height:1.5;">This is an official communication. Do not reply to this email.</td></tr><tr><td style="height:3px;background:#b91c1c;font-size:0;line-height:0;">&nbsp;</td></tr></table></td></tr></table></body></html>`,
	},
	{
		ID: "tpl_sys_002", Name: "Payment Confirmation",
		Subject: "Payment Confirmation - @1stparam | @today",
		Scope:   "system", CreatedBy: "SYSTEM",
		CreatedAt: time.Now().Add(-60 * 24 * time.Hour),
		UpdatedAt: time.Now().Add(-5 * 24 * time.Hour),
		Tags:      []string{"payment", "confirmation", "receipt"}, UsageCount: 891,
		Body: `<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Payment Confirmation</title></head><body style="margin:0;padding:0;background:#f0f0f0;"><table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0" style="background:#f0f0f0;"><tr><td align="center" style="padding:24px 12px;"><table role="presentation" width="600" cellpadding="0" cellspacing="0" border="0" style="width:600px;max-width:600px;background:#ffffff;border-collapse:collapse;"><tr><td style="height:5px;background:#b91c1c;font-size:0;line-height:0;">&nbsp;</td></tr><tr><td style="padding:20px 32px 16px;background:#ffffff;border-bottom:1px solid #e5e7eb;"><table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0"><tr><td style="font-family:Arial,Helvetica,sans-serif;"><p style="margin:0;font-size:15px;font-weight:700;color:#b91c1c;letter-spacing:0.04em;text-transform:uppercase;">Nigeria Revenue Service</p><p style="margin:3px 0 0;font-size:11px;color:#6b7280;">Office of the Executive Chairman</p></td><td style="text-align:right;vertical-align:middle;white-space:nowrap;font-family:Arial,Helvetica,sans-serif;font-size:11px;color:#9ca3af;">Date: @today</td></tr></table></td></tr><tr><td style="padding:32px 32px 8px;font-family:Arial,Helvetica,sans-serif;font-size:14px;color:#374151;line-height:1.7;"><p style="margin:0 0 8px;">Hello, <strong>@1stparam</strong></p><p style="margin:0 0 20px;color:#4b5563;">We have successfully received and processed your payment.</p></td></tr><tr><td style="padding:0 32px 24px;"><table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0" style="background:#f9fafb;"><tr><td style="padding:20px 24px;font-family:Arial,Helvetica,sans-serif;"><table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0"><tr><td style="padding:7px 0;font-size:12px;color:#6b7280;border-bottom:1px solid #eeeeee;">Taxpayer ID</td><td style="padding:7px 0;font-size:13px;font-weight:700;color:#111827;text-align:right;border-bottom:1px solid #eeeeee;">@2ndparam</td></tr><tr><td style="padding:7px 0;font-size:12px;color:#6b7280;border-bottom:1px solid #eeeeee;">Tax Office</td><td style="padding:7px 0;font-size:13px;font-weight:700;color:#111827;text-align:right;border-bottom:1px solid #eeeeee;">@3rdparam</td></tr><tr><td style="padding:7px 0;font-size:12px;color:#6b7280;border-bottom:1px solid #eeeeee;">Date</td><td style="padding:7px 0;font-size:13px;font-weight:700;color:#111827;text-align:right;border-bottom:1px solid #eeeeee;">@today</td></tr><tr><td style="padding:7px 0;font-size:12px;color:#6b7280;">Assessment Period</td><td style="padding:7px 0;font-size:13px;font-weight:700;color:#111827;text-align:right;">@5thparam</td></tr></table></td></tr></table></td></tr><tr><td style="padding:0 32px 28px;font-family:Arial,Helvetica,sans-serif;font-size:14px;color:#374151;line-height:1.6;"><p style="margin:0 0 4px;">Yours faithfully,</p><p style="margin:0;font-size:14px;font-weight:700;color:#111827;">Nigeria Revenue Service</p></td></tr><tr><td style="padding:14px 32px;background:#f9fafb;border-top:1px solid #e5e7eb;font-family:Arial,Helvetica,sans-serif;font-size:11px;color:#9ca3af;text-align:center;line-height:1.5;">This is an automated payment receipt. Please retain for your records.</td></tr><tr><td style="height:3px;background:#b91c1c;font-size:0;line-height:0;">&nbsp;</td></tr></table></td></tr></table></body></html>`,
	},
	{
		ID: "tpl_personal_001", Name: "Custom Welcome",
		Subject: "Welcome - @1stparam",
		Scope:   "personal", CreatedBy: "AJANA OLAYIWOLA",
		CreatedAt: time.Now().Add(-7 * 24 * time.Hour),
		UpdatedAt: time.Now().Add(-1 * 24 * time.Hour),
		Tags:      []string{"welcome", "onboarding"}, UsageCount: 12,
		Body: `<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Welcome</title></head><body style="margin:0;padding:0;background:#f0f0f0;"><table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0" style="background:#f0f0f0;"><tr><td align="center" style="padding:24px 12px;"><table role="presentation" width="600" cellpadding="0" cellspacing="0" border="0" style="width:600px;max-width:600px;background:#ffffff;border-collapse:collapse;"><tr><td style="height:5px;background:#b91c1c;font-size:0;line-height:0;">&nbsp;</td></tr><tr><td style="padding:20px 32px 16px;background:#ffffff;border-bottom:1px solid #e5e7eb;"><table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0"><tr><td style="font-family:Arial,Helvetica,sans-serif;"><p style="margin:0;font-size:15px;font-weight:700;color:#b91c1c;letter-spacing:0.04em;text-transform:uppercase;">Nigeria Revenue Service</p><p style="margin:3px 0 0;font-size:11px;color:#6b7280;">Office of the Executive Chairman</p></td><td style="text-align:right;vertical-align:middle;white-space:nowrap;font-family:Arial,Helvetica,sans-serif;font-size:11px;color:#9ca3af;">Date: @today</td></tr></table></td></tr><tr><td style="padding:32px 32px 8px;font-family:Arial,Helvetica,sans-serif;font-size:14px;color:#374151;line-height:1.7;"><p style="margin:0 0 16px;">Dear <strong>@1stparam</strong>,</p><p style="margin:0 0 16px;">Your taxpayer ID is <strong>@2ndparam</strong> and your registered tax office is <strong>@3rdparam</strong>.</p><p style="margin:0 0 16px;">Welcome to the Nigeria Revenue Service portal. Your account is now active.</p></td></tr><tr><td style="padding:0 32px 28px;font-family:Arial,Helvetica,sans-serif;font-size:14px;color:#374151;line-height:1.6;"><p style="margin:0 0 4px;">Yours faithfully,</p><p style="margin:0;font-size:14px;font-weight:700;color:#111827;">Nigeria Revenue Service</p></td></tr><tr><td style="padding:14px 32px;background:#f9fafb;border-top:1px solid #e5e7eb;font-family:Arial,Helvetica,sans-serif;font-size:11px;color:#9ca3af;text-align:center;line-height:1.5;">This is an official communication from the Nigeria Revenue Service. Do not reply to this email.</td></tr><tr><td style="height:3px;background:#b91c1c;font-size:0;line-height:0;">&nbsp;</td></tr></table></td></tr></table></body></html>`,
	},
}

// ══════════════════════════════════════════════════════════════════════════════
// USER / PROFILE STORE
// ══════════════════════════════════════════════════════════════════════════════

type User struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	Email        string    `json:"email"`
	Rank         string    `json:"rank"`
	IsHead       string    `json:"is_head"`
	Unit         string    `json:"unit"`
	TaxOffice    string    `json:"tax_office"`
	IsSuperAdmin bool      `json:"is_superadmin"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type DeleteLog struct {
	UserID            string    `json:"user_id"`
	UserEmail         string    `json:"user_email"`
	UserDeleted       bool      `json:"user_deleted"`
	TypeConfirmation  string    `json:"type_confirmation"`
	TimestampOfDelete time.Time `json:"timestamp_of_delete"`
}

var currentUser = User{
	ID:           "usr_001",
	Name:         "AJANA OLAYIWOLA",
	Email:        "ajana@nrs.gov.ng",
	Rank:         "Senior Director",
	IsHead:       "YES",
	Unit:         "IT Infrastructure",
	TaxOffice:    "Lagos Mainland",
	IsSuperAdmin: false,
	CreatedAt:    time.Now().Add(-365 * 24 * time.Hour),
	UpdatedAt:    time.Now().Add(-30 * 24 * time.Hour),
}

const currentUserIRNo = "12345"

var invitedUsers []User
var deleteLogs []DeleteLog

// ══════════════════════════════════════════════════════════════════════════════
// RECIPIENT STORE
// ══════════════════════════════════════════════════════════════════════════════

var dummyRecipients = []fiber.Map{
	{"email": "john.doe@example.com", "1stparam": "JOHN DOE ENTERPRISES LTD", "2ndparam": "12345678-0001", "3rdparam": "Lagos Mainland", "4thparam": "12 Broad St, Lagos Island", "5thparam": "January 2025"},
	{"email": "jane.smith@gmail.com", "1stparam": "JANE SMITH & CO", "2ndparam": "23456789-0002", "3rdparam": "Abuja FCT", "4thparam": "45 Wuse Zone 4, Abuja", "5thparam": "February 2025"},
	{"email": "bob.wilson@company.ng", "1stparam": "BOB WILSON TRADING", "2ndparam": "34567890-0003", "3rdparam": "Kano State", "4thparam": "7 Kano Road, Kano", "5thparam": "March 2025"},
	{"email": "alice.chen@enterprise.com", "1stparam": "ALICE CHEN GLOBAL LTD", "2ndparam": "45678901-0004", "3rdparam": "Port Harcourt", "4thparam": "3 Trans Amadi, PH", "5thparam": "April 2025"},
	{"email": "charlie.brown@consulting.ng", "1stparam": "CHARLIE BROWN CONSULT", "2ndparam": "56789012-0005", "3rdparam": "Ibadan", "4thparam": "22 Ring Road, Ibadan", "5thparam": "May 2025"},
	{"email": "diana.adeyemi@lawfirm.com", "1stparam": "DIANA ADEYEMI CHAMBERS", "2ndparam": "67890123-0006", "3rdparam": "Lagos Island", "4thparam": "10 Marina Street, Lagos Island", "5thparam": "June 2025"},
	{"email": "edward.nwosu@bank.ng", "1stparam": "EDWARD NWOSU HOLDINGS", "2ndparam": "78901234-0007", "3rdparam": "Enugu", "4thparam": "5 Independence Layout, Enugu", "5thparam": "July 2025"},
	{"email": "fiona.ade@audit.ng", "1stparam": "FIONA ADE VENTURES", "2ndparam": "89012345-0008", "3rdparam": "Lagos Mainland", "4thparam": "33 Apapa Road, Lagos", "5thparam": "August 2025"},
	{"email": "george.musa@tech.com", "1stparam": "GEORGE MUSA TECH LTD", "2ndparam": "90123456-0009", "3rdparam": "Abuja FCT", "4thparam": "18 Garki District, Abuja", "5thparam": "September 2025"},
	{"email": "helen.obi@services.ng", "1stparam": "HELEN OBI SERVICES", "2ndparam": "01234567-0010", "3rdparam": "Anambra", "4thparam": "9 Awka Road, Onitsha", "5thparam": "October 2025"},
	{"email": "ibrahim.bello@trade.ng", "1stparam": "IBRAHIM BELLO TRADING CO", "2ndparam": "11223344-0011", "3rdparam": "Kano State", "4thparam": "40 Bompai Road, Kano", "5thparam": "November 2025"},
	{"email": "joy.amara@logistics.com", "1stparam": "JOY AMARA LOGISTICS LTD", "2ndparam": "22334455-0012", "3rdparam": "Rivers State", "4thparam": "15 Aba Road, Port Harcourt", "5thparam": "December 2025"},
	{"email": "kemal.yusuf@imports.ng", "1stparam": "KEMAL YUSUF IMPORTS", "2ndparam": "33445566-0013", "3rdparam": "Sokoto", "4thparam": "3 Sultan Road, Sokoto", "5thparam": "January 2025"},
	{"email": "lara.ojo@fashion.com", "1stparam": "LARA OJO FASHION HOUSE", "2ndparam": "44556677-0014", "3rdparam": "Lagos Island", "4thparam": "7 Balogun Market, Lagos Island", "5thparam": "February 2025"},
	{"email": "mike.okonkwo@constructs.ng", "1stparam": "MIKE OKONKWO CONSTRUCTS", "2ndparam": "55667788-0015", "3rdparam": "Abuja FCT", "4thparam": "22 Jabi District, Abuja", "5thparam": "March 2025"},
}

// ══════════════════════════════════════════════════════════════════════════════
// MAIN
// ══════════════════════════════════════════════════════════════════════════════

func main() {
	app := fiber.New(fiber.Config{AppName: "MailService v1.0"})
	app.Use(logger.New())
	app.Use(recover.New())

	// /static always public — CSS/JS/images load before any auth check
	app.Static("/static", "./FRONTEND")

	// ── Rate limiters ──────────────────────────────────────────────────────────
	// pagesLimiter := newRateLimiter("pagesRateLimiter", 500, time.Hour)
	authAPILimiter := newRateLimiter("authAPIRequestsLimiter", 5000, time.Hour)
	loginAPILimiter := newRateLimiter("loginAPIRequestLimiter", 150, time.Hour)

	// ══════════════════════════════════════════════════════════════════════════
	// PUBLIC ROUTES — login page + SSO/auth endpoints
	// loginAPILimiter (150/hr) only — no authMiddleware.
	// ══════════════════════════════════════════════════════════════════════════

	app.Get("/login", loginAPILimiter.middleware(), func(c *fiber.Ctx) error {
		return c.SendFile("./FRONTEND/login/index.html")
	})

	// GET /api/v1/auth/sso/initiate
	// Generates a one-time CSRF state token and returns a dummy callback URL.
	app.Get("/api/v1/auth/sso/initiate", loginAPILimiter.middleware(), func(c *fiber.Ctx) error {
		// In production: redirect to real IdP OAuth2 URL.
		// Here we simulate: generate state, store it, redirect straight to our callback.
		state := fmt.Sprintf("state_%s", strconv.FormatInt(time.Now().UnixNano(), 36))
		pendingStates[state] = true
		return c.Redirect(fmt.Sprintf(
			"/api/v1/auth/sso/callback?code=dummy_%s&state=%s",
			strconv.FormatInt(time.Now().UnixMilli(), 36),
			state,
		), fiber.StatusFound)
	})

	// POST /api/v1/auth/sso/callback
	// Validates state (one-time), issues access + refresh tokens.
	// Always signs in as currentUser (AJANA OLAYIWOLA) in dummy mode.
	app.Get("/api/v1/auth/sso/callback", loginAPILimiter.middleware(), func(c *fiber.Ctx) error {
		code := c.Query("code")
		state := c.Query("state")
		type req struct{ Code, State string }
		b := req{Code: code, State: state}
		if b.Code == "" {
			return c.Redirect("/login?error=missing_code", fiber.StatusFound)
		}

		if b.State == "" || !pendingStates[b.State] {
			return c.Redirect("/login?error=invalid_state", fiber.StatusFound)
		}
		delete(pendingStates, b.State)

		log.Printf("[SSO Callback] Authenticated: %s <%s>", currentUser.Name, currentUser.Email)

		// Redirect to /login with tokens + user info in query params.
		// Frontend LoginModel.handleCallbackParams() reads these, saves to
		// localStorage via AuthManager, cleans the URL, then goes to /.
		params := fmt.Sprintf(
			"/login?token=abcd&refresh=qwiue&id=%s&name=%s&email=%s&rank=%s&is_head=%s&unit=%s&tax_office=%s",
			currentUser.ID,
			currentUser.Name,
			currentUser.Email,
			currentUser.Rank,
			currentUser.IsHead,
			currentUser.Unit,
			currentUser.TaxOffice,
		)
		return c.Redirect(params, fiber.StatusFound)
	})

	// POST /api/v1/auth/token/refresh
	// Accepts rt_ prefixed token or dummy "qwiue".
	// Always returns access_token="abcd", refresh_token="qwiue".
	app.Post("/api/v1/auth/token/refresh", loginAPILimiter.middleware(), func(c *fiber.Ctx) error {
		type req struct {
			RefreshToken string `json:"refresh_token"`
		}
		var b req
		if err := c.BodyParser(&b); err != nil {
			return c.Status(400).JSON(fiber.Map{"success": false, "message": "Invalid request body"})
		}
		if b.RefreshToken == "" {
			return c.Status(400).JSON(fiber.Map{"success": false, "message": "Refresh token is required"})
		}
		if !strings.HasPrefix(b.RefreshToken, "rt_") && b.RefreshToken != "qwiue" {
			return c.Status(401).JSON(fiber.Map{
				"success": false,
				"message": "Invalid or expired refresh token. Please sign in again.",
			})
		}

		log.Printf("[TokenRefresh] Issued dummy tokens for user %s", currentUser.ID)

		return c.JSON(fiber.Map{
			"success":       true,
			"access_token":  "abcd",
			"refresh_token": "qwiue",
			"expires_at":    time.Now().Add(8 * time.Hour).Format(time.RFC3339),
			"token_type":    "Bearer",
		})
	})

	// POST /api/v1/auth/logout
	// Invalidates session server-side. Frontend clears its own storage.
	app.Post("/api/v1/auth/logout", loginAPILimiter.middleware(), func(c *fiber.Ctx) error {
		token := strings.TrimPrefix(c.Get("Authorization"), "Bearer ")
		if token == "" {
			token = c.Cookies("ms_access_token")
		}
		if token != "" {
			log.Printf("[Logout] user=%s token=%s...", currentUser.Email, token[:minInt(8, len(token))])
		}
		return c.JSON(fiber.Map{"success": true, "message": "Logged out successfully."})
	})

	// ── Page routes — serve HTML directly, no server-side redirect ──────────────
	// Auth is enforced on /api/v1/* (401 JSON). Each page's JS controller
	// calls AuthManager which reads the 401 and redirects to /login itself.

	app.Get("/", func(c *fiber.Ctx) error { return c.SendFile("./FRONTEND/dashboard/index.html") })
	app.Get("/home", func(c *fiber.Ctx) error { return c.SendFile("./FRONTEND/home/index.html") })
	app.Get("/contact", func(c *fiber.Ctx) error { return c.SendFile("./FRONTEND/contact/index.html") })
	app.Get("/email-addresses", func(c *fiber.Ctx) error { return c.SendFile("./FRONTEND/email-addresses/index.html") })
	app.Get("/saved-templates", func(c *fiber.Ctx) error { return c.SendFile("./FRONTEND/saved-templates/index.html") })
	app.Get("/send-email", func(c *fiber.Ctx) error { return c.SendFile("./FRONTEND/send-email/index.html") })
	app.Get("/profile", func(c *fiber.Ctx) error { return c.SendFile("./FRONTEND/profile/index.html") })
	app.Get("/past-emails", func(c *fiber.Ctx) error { return c.SendFile("./FRONTEND/past-emails/index.html") })

	// ══════════════════════════════════════════════════════════════════════════
	// PROTECTED API ROUTES — authAPILimiter (5000/hr) + authMiddleware
	// ══════════════════════════════════════════════════════════════════════════

	api := app.Group("/api/v1", authAPILimiter.middleware(), authMiddleware)

	// ── Dashboard ──────────────────────────────────────────────────────────────

	api.Get("/dashboard/metrics", func(c *fiber.Ctx) error {
		days, _ := strconv.Atoi(c.Query("days", "30"))
		m := float64(days) / 30.0
		sent, delivered := int(1247*m), int(1198*m)
		bounced, failed := int(32*m), int(17*m)
		opened, clicked := int(987*m), int(654*m)
		complained, unsubscribed := int(8*m), int(12*m)
		return c.JSON(fiber.Map{"success": true, "data": fiber.Map{
			"summary": fiber.Map{
				"sent": sent, "delivered": delivered, "bounced": bounced, "failed": failed,
				"opened": opened, "clicked": clicked, "complained": complained, "unsubscribed": unsubscribed,
			},
			"rates": fiber.Map{
				"delivery_rate":  percent(delivered, sent),
				"open_rate":      percent(opened, delivered),
				"click_rate":     percent(clicked, delivered),
				"bounce_rate":    percent(bounced, sent),
				"complaint_rate": percent(complained, sent),
			},
			"time_period": days,
		}})
	})

	api.Get("/dashboard/email-addresses", func(c *fiber.Ctx) error {
		limit, _ := strconv.Atoi(c.Query("limit", "5"))
		ea := []fiber.Map{
			{"sender_name": "NRS Admin", "address": "admin@nrs.gov.ng", "sent_count": 456},
			{"sender_name": "Support Team", "address": "support@nrs.gov.ng", "sent_count": 234},
			{"sender_name": "Info Desk", "address": "info@nrs.gov.ng", "sent_count": 189},
			{"sender_name": "No Reply", "address": "noreply@nrs.gov.ng", "sent_count": 145},
			{"sender_name": "Marketing Team", "address": "marketing@nrs.gov.ng", "sent_count": 98},
			{"sender_name": "Billing Dept", "address": "billing@nrs.gov.ng", "sent_count": 67},
			{"sender_name": "Human Resources", "address": "hr@nrs.gov.ng", "sent_count": 45},
		}
		if limit > len(ea) {
			limit = len(ea)
		}
		return c.JSON(fiber.Map{"success": true, "data": ea[:limit]})
	})

	api.Post("/dashboard/email-addresses/add", func(c *fiber.Ctx) error {
		type req struct{ SenderName, Address string }
		var b req
		if err := c.BodyParser(&b); err != nil {
			return c.Status(400).JSON(fiber.Map{"success": false, "message": "Invalid body"})
		}
		if b.SenderName == "" || b.Address == "" {
			return c.Status(400).JSON(fiber.Map{"success": false, "message": "Both fields required"})
		}
		return c.Status(201).JSON(fiber.Map{"success": true, "message": "Email address added",
			"data": fiber.Map{"sender_name": b.SenderName, "address": b.Address, "sent_count": 0}})
	})

	api.Get("/dashboard/user-profile", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"success": true, "data": fiber.Map{
			"name": currentUser.Name, "email": currentUser.Email,
			"rank": currentUser.Rank, "is_head": currentUser.IsHead,
			"unit": currentUser.Unit, "tax_office": currentUser.TaxOffice,
		}})
	})

	api.Get("/dashboard/event-logs", func(c *fiber.Ctx) error {
		limit, _ := strconv.Atoi(c.Query("limit", "20"))
		events := []fiber.Map{
			{"timestamp": time.Now().Add(-2 * time.Hour).Format("2006-01-02 15:04:05"), "recipient": "john.doe@example.com", "event": "delivered", "details": "Message accepted"},
			{"timestamp": time.Now().Add(-5 * time.Hour).Format("2006-01-02 15:04:05"), "recipient": "jane.smith@example.com", "event": "opened", "details": "Opened on Gmail"},
			{"timestamp": time.Now().Add(-24 * time.Hour).Format("2006-01-02 15:04:05"), "recipient": "bob.wilson@example.com", "event": "clicked", "details": "Clicked campaign link"},
			{"timestamp": time.Now().Add(-48 * time.Hour).Format("2006-01-02 15:04:05"), "recipient": "invalid@bad.com", "event": "bounced", "details": "Hard bounce"},
			{"timestamp": time.Now().Add(-72 * time.Hour).Format("2006-01-02 15:04:05"), "recipient": "temp@fail.com", "event": "failed", "details": "Temporary failure"},
		}
		if limit > len(events) {
			limit = len(events)
		}
		return c.JSON(fiber.Map{"success": true, "data": events[:limit]})
	})

	// ── Nav ────────────────────────────────────────────────────────────────────

	api.Get("/nav/profile", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"success": true, "user": fiber.Map{
			"name":  currentUser.Name,
			"email": currentUser.Email,
		}})
	})

	api.Post("/contact", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"success": true, "message": "Message received"})
	})

	api.Get("/auth/is-superadmin", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"success":       true,
			"is_superadmin": currentUser.IsSuperAdmin || isSuperAdmin(c),
		})
	})

	// ── Profile ────────────────────────────────────────────────────────────────

	api.Get("/profile", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"success": true,
			"data": fiber.Map{
				"id": currentUser.ID, "name": currentUser.Name, "email": currentUser.Email,
				"rank": currentUser.Rank, "is_head": currentUser.IsHead,
				"unit": currentUser.Unit, "tax_office": currentUser.TaxOffice,
				"is_superadmin": currentUser.IsSuperAdmin || isSuperAdmin(c),
				"ir_no":         currentUserIRNo,
				"created_at":    currentUser.CreatedAt.Format(time.RFC3339),
				"updated_at":    currentUser.UpdatedAt.Format(time.RFC3339),
			},
		})
	})

	api.Put("/profile/update", func(c *fiber.Ctx) error {
		type req struct {
			Rank      string `json:"rank"`
			Unit      string `json:"unit"`
			TaxOffice string `json:"tax_office"`
			IsHead    string `json:"is_head"`
		}
		var b req
		if err := c.BodyParser(&b); err != nil {
			return c.Status(400).JSON(fiber.Map{"success": false, "message": "Invalid request body"})
		}
		if b.Rank != "" {
			currentUser.Rank = b.Rank
		}
		if b.Unit != "" {
			currentUser.Unit = b.Unit
		}
		if b.TaxOffice != "" {
			currentUser.TaxOffice = b.TaxOffice
		}
		if b.IsHead == "YES" || b.IsHead == "NO" {
			currentUser.IsHead = b.IsHead
		}
		currentUser.UpdatedAt = time.Now()
		return c.JSON(fiber.Map{
			"success": true, "message": "Profile updated successfully",
			"data": fiber.Map{
				"id": currentUser.ID, "name": currentUser.Name, "email": currentUser.Email,
				"rank": currentUser.Rank, "is_head": currentUser.IsHead,
				"unit": currentUser.Unit, "tax_office": currentUser.TaxOffice,
				"is_superadmin": currentUser.IsSuperAdmin || isSuperAdmin(c),
				"ir_no":         currentUserIRNo,
				"updated_at":    currentUser.UpdatedAt.Format(time.RFC3339),
			},
		})
	})

	api.Post("/profile/invite", func(c *fiber.Ctx) error {
		type req struct {
			Name         string `json:"name"`
			Email        string `json:"email"`
			TaxOffice    string `json:"tax_office"`
			Rank         string `json:"rank"`
			Unit         string `json:"unit"`
			IsHead       string `json:"is_head"`
			IsSuperAdmin bool   `json:"is_superadmin"`
		}
		var b req
		if err := c.BodyParser(&b); err != nil {
			return c.Status(400).JSON(fiber.Map{"success": false, "message": "Invalid request body"})
		}
		if b.Name == "" {
			return c.Status(400).JSON(fiber.Map{"success": false, "message": "Name is required"})
		}
		if b.Email == "" {
			return c.Status(400).JSON(fiber.Map{"success": false, "message": "Email address is required"})
		}
		if b.TaxOffice == "" {
			return c.Status(400).JSON(fiber.Map{"success": false, "message": "Tax office is required"})
		}
		if strings.EqualFold(currentUser.Email, b.Email) {
			return c.Status(409).JSON(fiber.Map{"success": false, "message": "A user with this email already exists"})
		}
		for _, u := range invitedUsers {
			if strings.EqualFold(u.Email, b.Email) {
				return c.Status(409).JSON(fiber.Map{"success": false, "message": "A user with this email already exists"})
			}
		}
		if b.IsHead == "" {
			b.IsHead = "NO"
		}
		grantSuperAdmin := b.IsSuperAdmin && (currentUser.IsSuperAdmin || isSuperAdmin(c))
		now := time.Now()
		newUser := User{
			ID:    "usr_" + strconv.FormatInt(now.UnixMilli(), 36),
			Name:  strings.ToUpper(strings.TrimSpace(b.Name)),
			Email: strings.ToLower(strings.TrimSpace(b.Email)),
			Rank:  b.Rank, IsHead: strings.ToUpper(b.IsHead),
			Unit: b.Unit, TaxOffice: b.TaxOffice,
			IsSuperAdmin: grantSuperAdmin, CreatedAt: now, UpdatedAt: now,
		}
		invitedUsers = append(invitedUsers, newUser)
		log.Printf("[Invite] user=%s email=%s superadmin=%v invited_by=%s",
			newUser.Name, newUser.Email, newUser.IsSuperAdmin, currentUser.Email)
		return c.Status(201).JSON(fiber.Map{
			"success": true,
			"message": fmt.Sprintf("Invitation sent to %s. They will receive SSO login instructions.", newUser.Email),
			"data":    newUser,
		})
	})

	api.Delete("/profile/delete", func(c *fiber.Ctx) error {
		type req struct {
			Confirmation string `json:"confirmation"`
		}
		var b req
		if err := c.BodyParser(&b); err != nil {
			return c.Status(400).JSON(fiber.Map{"success": false, "message": "Invalid request body"})
		}
		if b.Confirmation == "" {
			return c.Status(400).JSON(fiber.Map{"success": false, "message": "Confirmation statement is required"})
		}
		const requiredPrefix = "YES, DELETE MY ACCOUNT. IR NO. IS "
		if !strings.HasPrefix(b.Confirmation, requiredPrefix) || len(b.Confirmation) <= len(requiredPrefix) {
			return c.Status(400).JSON(fiber.Map{
				"success": false,
				"message": `Statement must begin with "YES, DELETE MY ACCOUNT. IR NO. IS " followed by your IR number.`,
			})
		}
		entry := DeleteLog{
			UserID: currentUser.ID, UserEmail: currentUser.Email,
			UserDeleted: true, TypeConfirmation: b.Confirmation,
			TimestampOfDelete: time.Now(),
		}
		deleteLogs = append(deleteLogs, entry)
		log.Printf("[AccountDeletion] user_id=%s email=%s confirmation=%q timestamp=%s",
			entry.UserID, entry.UserEmail, entry.TypeConfirmation,
			entry.TimestampOfDelete.Format(time.RFC3339))
		return c.JSON(fiber.Map{
			"success": true,
			"message": "Account deletion recorded. You will be logged out.",
			"logged":  true,
		})
	})

	// ── Templates ─────────────────────────────────────────────────────────────
	// Static sub-paths (/meta/query-details, /preview) BEFORE /:id wildcard.

	api.Get("/templates", func(c *fiber.Ctx) error {
		scope := c.Query("scope", "all")
		result := []Template{}
		for _, t := range dummyTemplates {
			if scope == "all" || t.Scope == scope {
				result = append(result, t)
			}
		}
		return c.JSON(fiber.Map{"success": true, "templates": result, "total": len(result)})
	})

	api.Get("/templates/meta/query-details", func(c *fiber.Ctx) error {
		now := time.Now()
		fields := []fiber.Map{}
		for i := 1; i <= 30; i++ {
			fields = append(fields, fiber.Map{
				"key":      fmt.Sprintf("@%sparam", ordinals[i]),
				"label":    fmt.Sprintf("%s Parameter", ordinals[i]),
				"example":  fmt.Sprintf("Sample value %d", i),
				"category": "params",
			})
		}
		monthFmt := "January 2006"
		fields = append(fields,
			fiber.Map{"key": "@today", "label": "Today", "example": now.Format("02 Jan 2006"), "category": "date"},
			fiber.Map{"key": "@today+1", "label": "Today + 1 day", "example": now.AddDate(0, 0, 1).Format("02 Jan 2006"), "category": "date"},
			fiber.Map{"key": "@today+7", "label": "Today + 7 days", "example": now.AddDate(0, 0, 7).Format("02 Jan 2006"), "category": "date"},
			fiber.Map{"key": "@today+14", "label": "Today + 14 days", "example": now.AddDate(0, 0, 14).Format("02 Jan 2006"), "category": "date"},
			fiber.Map{"key": "@today+21", "label": "Today + 21 days", "example": now.AddDate(0, 0, 21).Format("02 Jan 2006"), "category": "date"},
			fiber.Map{"key": "@today+30", "label": "Today + 30 days", "example": now.AddDate(0, 0, 30).Format("02 Jan 2006"), "category": "date"},
			fiber.Map{"key": "@today-1", "label": "Today - 1 day", "example": now.AddDate(0, 0, -1).Format("02 Jan 2006"), "category": "date"},
			fiber.Map{"key": "@today-7", "label": "Today - 7 days", "example": now.AddDate(0, 0, -7).Format("02 Jan 2006"), "category": "date"},
			fiber.Map{"key": "@today-14", "label": "Today - 14 days", "example": now.AddDate(0, 0, -14).Format("02 Jan 2006"), "category": "date"},
			fiber.Map{"key": "@today-21", "label": "Today - 21 days", "example": now.AddDate(0, 0, -21).Format("02 Jan 2006"), "category": "date"},
			fiber.Map{"key": "@today-30", "label": "Today - 30 days", "example": now.AddDate(0, 0, -30).Format("02 Jan 2006"), "category": "date"},
			fiber.Map{"key": "@this_month", "label": "This month", "example": now.Format(monthFmt), "category": "month"},
			fiber.Map{"key": "@this_month+1", "label": "Month + 1", "example": now.AddDate(0, 1, 0).Format(monthFmt), "category": "month"},
			fiber.Map{"key": "@this_month+3", "label": "Month + 3", "example": now.AddDate(0, 3, 0).Format(monthFmt), "category": "month"},
			fiber.Map{"key": "@this_month+9", "label": "Month + 9", "example": now.AddDate(0, 9, 0).Format(monthFmt), "category": "month"},
			fiber.Map{"key": "@this_month+12", "label": "Month + 12", "example": now.AddDate(0, 12, 0).Format(monthFmt), "category": "month"},
			fiber.Map{"key": "@this_month-1", "label": "Month - 1", "example": now.AddDate(0, -1, 0).Format(monthFmt), "category": "month"},
			fiber.Map{"key": "@this_month-3", "label": "Month - 3", "example": now.AddDate(0, -3, 0).Format(monthFmt), "category": "month"},
			fiber.Map{"key": "@this_month-9", "label": "Month - 9", "example": now.AddDate(0, -9, 0).Format(monthFmt), "category": "month"},
			fiber.Map{"key": "@this_month-12", "label": "Month - 12", "example": now.AddDate(0, -12, 0).Format(monthFmt), "category": "month"},
			fiber.Map{"key": "@this_year", "label": "This year", "example": fmt.Sprintf("%d", now.Year()), "category": "year"},
			fiber.Map{"key": "@this_year+1", "label": "Year + 1", "example": fmt.Sprintf("%d", now.Year()+1), "category": "year"},
			fiber.Map{"key": "@this_year+3", "label": "Year + 3", "example": fmt.Sprintf("%d", now.Year()+3), "category": "year"},
			fiber.Map{"key": "@this_year+5", "label": "Year + 5", "example": fmt.Sprintf("%d", now.Year()+5), "category": "year"},
			fiber.Map{"key": "@this_year-1", "label": "Year - 1", "example": fmt.Sprintf("%d", now.Year()-1), "category": "year"},
			fiber.Map{"key": "@this_year-3", "label": "Year - 3", "example": fmt.Sprintf("%d", now.Year()-3), "category": "year"},
			fiber.Map{"key": "@this_year-5", "label": "Year - 5", "example": fmt.Sprintf("%d", now.Year()-5), "category": "year"},
		)
		return c.JSON(fiber.Map{"success": true, "fields": fields})
	})

	api.Post("/templates/preview", func(c *fiber.Ctx) error {
		type req struct {
			DateFormat string `json:"date_format"`
		}
		var b req
		_ = c.BodyParser(&b)
		dateFmt := "02 Jan 2006"
		switch b.DateFormat {
		case "02/01/2006", "01/02/2006", "2006-01-02", "January 02, 2006", "02 January 2006":
			dateFmt = b.DateFormat
		}
		now := time.Now()
		sample := fiber.Map{
			"@1stparam": "John Doe Enterprises Ltd", "@2ndparam": "12345678-0001",
			"@3rdparam": "Lagos Mainland", "@4thparam": "12 Broad Street, Lagos Island",
			"@5thparam": "January 2025", "@6thparam": "NGN 450,000.00",
			"@7thparam": now.Format(dateFmt), "@8thparam": "REF-2026-04-9821",
			"@9thparam": "Senior Director", "@10thparam": "IT Infrastructure",
			"@today":         now.Format(dateFmt),
			"@today+1":       now.AddDate(0, 0, 1).Format(dateFmt),
			"@today+7":       now.AddDate(0, 0, 7).Format(dateFmt),
			"@today+14":      now.AddDate(0, 0, 14).Format(dateFmt),
			"@today+21":      now.AddDate(0, 0, 21).Format(dateFmt),
			"@today+30":      now.AddDate(0, 0, 30).Format(dateFmt),
			"@today-1":       now.AddDate(0, 0, -1).Format(dateFmt),
			"@today-7":       now.AddDate(0, 0, -7).Format(dateFmt),
			"@today-14":      now.AddDate(0, 0, -14).Format(dateFmt),
			"@today-21":      now.AddDate(0, 0, -21).Format(dateFmt),
			"@today-30":      now.AddDate(0, 0, -30).Format(dateFmt),
			"@this_month":    now.Format("January 2006"),
			"@this_month+1":  now.AddDate(0, 1, 0).Format("January 2006"),
			"@this_month+3":  now.AddDate(0, 3, 0).Format("January 2006"),
			"@this_month+9":  now.AddDate(0, 9, 0).Format("January 2006"),
			"@this_month+12": now.AddDate(0, 12, 0).Format("January 2006"),
			"@this_month-1":  now.AddDate(0, -1, 0).Format("January 2006"),
			"@this_month-3":  now.AddDate(0, -3, 0).Format("January 2006"),
			"@this_month-9":  now.AddDate(0, -9, 0).Format("January 2006"),
			"@this_month-12": now.AddDate(0, -12, 0).Format("January 2006"),
			"@this_year":     fmt.Sprintf("%d", now.Year()),
			"@this_year+1":   fmt.Sprintf("%d", now.Year()+1),
			"@this_year+3":   fmt.Sprintf("%d", now.Year()+3),
			"@this_year+5":   fmt.Sprintf("%d", now.Year()+5),
			"@this_year-1":   fmt.Sprintf("%d", now.Year()-1),
			"@this_year-3":   fmt.Sprintf("%d", now.Year()-3),
			"@this_year-5":   fmt.Sprintf("%d", now.Year()-5),
		}
		for i := 11; i <= 30; i++ {
			sample[fmt.Sprintf("@%sparam", ordinals[i])] = fmt.Sprintf("Value %d", i)
		}
		return c.JSON(fiber.Map{"success": true, "sample_data": sample, "date_format": dateFmt})
	})

	api.Get("/templates/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")
		for _, t := range dummyTemplates {
			if t.ID == id {
				return c.JSON(fiber.Map{"success": true, "template": t})
			}
		}
		return c.Status(404).JSON(fiber.Map{"success": false, "message": "Not found"})
	})

	api.Post("/templates", func(c *fiber.Ctx) error {
		type req struct {
			Name    string   `json:"name"`
			Subject string   `json:"subject"`
			Body    string   `json:"body"`
			Scope   string   `json:"scope"`
			Tags    []string `json:"tags"`
		}
		var b req
		if err := c.BodyParser(&b); err != nil {
			return c.Status(400).JSON(fiber.Map{"success": false, "message": "Invalid body"})
		}
		if b.Name == "" || b.Subject == "" || b.Body == "" {
			return c.Status(400).JSON(fiber.Map{"success": false, "message": "name, subject and body are required"})
		}
		if b.Scope == "" {
			b.Scope = "personal"
		}
		if b.Scope == "system" && !isSuperAdmin(c) {
			return c.Status(403).JSON(fiber.Map{"success": false, "message": "Only super admins can create system templates"})
		}
		if b.Scope != "personal" && b.Scope != "system" {
			return c.Status(400).JSON(fiber.Map{"success": false, "message": "Scope must be personal or system"})
		}
		now := time.Now()
		createdBy := currentUser.Name
		if b.Scope == "system" {
			createdBy = "SYSTEM"
		}
		tpl := Template{
			ID:   "tpl_" + strconv.FormatInt(now.UnixMilli(), 36),
			Name: b.Name, Subject: b.Subject, Body: b.Body,
			Scope: b.Scope, CreatedBy: createdBy,
			CreatedAt: now, UpdatedAt: now, Tags: b.Tags, UsageCount: 0,
		}
		if tpl.Tags == nil {
			tpl.Tags = []string{}
		}
		dummyTemplates = append(dummyTemplates, tpl)
		return c.Status(201).JSON(fiber.Map{"success": true, "message": "Template created", "template": tpl})
	})

	api.Put("/templates/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")
		type req struct {
			Name    string   `json:"name"`
			Subject string   `json:"subject"`
			Body    string   `json:"body"`
			Scope   string   `json:"scope"`
			Tags    []string `json:"tags"`
		}
		var b req
		if err := c.BodyParser(&b); err != nil {
			return c.Status(400).JSON(fiber.Map{"success": false, "message": "Invalid body"})
		}
		for i, t := range dummyTemplates {
			if t.ID != id {
				continue
			}
			if t.Scope == "system" && !isSuperAdmin(c) {
				return c.Status(403).JSON(fiber.Map{"success": false, "message": "Only super admins can edit system templates"})
			}
			if b.Scope == "system" && !isSuperAdmin(c) {
				return c.Status(403).JSON(fiber.Map{"success": false, "message": "Only super admins can set system scope"})
			}
			if b.Name != "" {
				dummyTemplates[i].Name = b.Name
			}
			if b.Subject != "" {
				dummyTemplates[i].Subject = b.Subject
			}
			if b.Body != "" {
				dummyTemplates[i].Body = b.Body
			}
			if b.Scope != "" && (b.Scope == "personal" || b.Scope == "system") {
				dummyTemplates[i].Scope = b.Scope
			}
			if b.Tags != nil {
				dummyTemplates[i].Tags = b.Tags
			}
			dummyTemplates[i].UpdatedAt = time.Now()
			return c.JSON(fiber.Map{"success": true, "message": "Updated", "template": dummyTemplates[i]})
		}
		return c.Status(404).JSON(fiber.Map{"success": false, "message": "Not found"})
	})

	api.Delete("/templates/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")
		for i, t := range dummyTemplates {
			if t.ID != id {
				continue
			}
			if t.Scope == "system" && !isSuperAdmin(c) {
				return c.Status(403).JSON(fiber.Map{"success": false, "message": "Only super admins can delete system templates"})
			}
			dummyTemplates = append(dummyTemplates[:i], dummyTemplates[i+1:]...)
			return c.JSON(fiber.Map{"success": true, "message": "Deleted"})
		}
		return c.Status(404).JSON(fiber.Map{"success": false, "message": "Not found"})
	})

	// ── Send Email ─────────────────────────────────────────────────────────────

	api.Get("/send-email/senders", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"success": true, "senders": []fiber.Map{
			{"id": "s1", "sender_name": "NRS Admin", "address": "admin@nrs.gov.ng"},
			{"id": "s2", "sender_name": "Support Team", "address": "support@nrs.gov.ng"},
			{"id": "s3", "sender_name": "Info Desk", "address": "info@nrs.gov.ng"},
			{"id": "s4", "sender_name": "No Reply", "address": "noreply@nrs.gov.ng"},
			{"id": "s5", "sender_name": "Marketing Team", "address": "marketing@nrs.gov.ng"},
			{"id": "s6", "sender_name": "Billing Dept", "address": "billing@nrs.gov.ng"},
		}})
	})

	api.Get("/send-email/search-recipients", func(c *fiber.Ctx) error {
		q := strings.ToLower(strings.TrimSpace(c.Query("q", "")))
		limit, _ := strconv.Atoi(c.Query("limit", "20"))
		if limit < 1 {
			limit = 20
		}
		result := []fiber.Map{}
		for _, r := range dummyRecipients {
			if q == "" {
				result = append(result, r)
			} else {
				p1 := strings.ToLower(fmt.Sprintf("%v", r["1stparam"]))
				email := strings.ToLower(fmt.Sprintf("%v", r["email"]))
				p2 := strings.ToLower(fmt.Sprintf("%v", r["2ndparam"]))
				if strings.Contains(p1, q) || strings.Contains(email, q) || strings.Contains(p2, q) {
					result = append(result, r)
				}
			}
			if len(result) >= limit {
				break
			}
		}
		return c.JSON(fiber.Map{"success": true, "recipients": result, "total": len(result)})
	})

	api.Post("/send-email/validate-recipients", func(c *fiber.Ctx) error {
		type req struct {
			Emails []string `json:"emails"`
		}
		var b req
		if err := c.BodyParser(&b); err != nil {
			return c.Status(400).JSON(fiber.Map{"success": false, "message": "Invalid body"})
		}
		valid := []fiber.Map{}
		invalid := []fiber.Map{}
		for i, email := range b.Emails {
			trimmed := strings.TrimSpace(email)
			atIdx := strings.LastIndex(trimmed, "@")
			if atIdx < 1 || !strings.Contains(trimmed[atIdx:], ".") || len(trimmed) < 6 {
				invalid = append(invalid, fiber.Map{"email": trimmed, "reason": "invalid format", "code": 550})
				continue
			}
			if i%13 == 12 {
				invalid = append(invalid, fiber.Map{"email": trimmed, "reason": "non-deliverable", "code": 551})
			} else if i%17 == 16 {
				invalid = append(invalid, fiber.Map{"email": trimmed, "reason": "non-existing @DNS", "code": 553})
			} else {
				valid = append(valid, fiber.Map{"email": trimmed})
			}
		}
		return c.JSON(fiber.Map{
			"success": true, "valid": valid, "invalid": invalid,
			"valid_count": len(valid), "invalid_count": len(invalid),
		})
	})

	api.Post("/send-email/dispatch", func(c *fiber.Ctx) error {
		type dispatchReq struct {
			SenderID      string                   `json:"sender_id"`
			SenderAddress string                   `json:"sender_address"`
			ReplyTo       string                   `json:"reply_to"`
			Subject       string                   `json:"subject"`
			Body          string                   `json:"body"`
			Mode          string                   `json:"mode"`
			JobID         string                   `json:"job_id"`
			Total         int                      `json:"total"`
			Recipients    []map[string]interface{} `json:"recipients"`
		}
		var b dispatchReq
		if err := c.BodyParser(&b); err != nil {
			return c.Status(400).JSON(fiber.Map{"success": false, "message": "Invalid body"})
		}
		if len(b.Recipients) == 0 {
			return c.Status(400).JSON(fiber.Map{"success": false, "message": "No recipients"})
		}
		if b.Subject == "" {
			return c.Status(400).JSON(fiber.Map{"success": false, "message": "Subject is required"})
		}
		jobID := b.JobID
		if jobID == "" {
			jobID = fmt.Sprintf("job_%s", strconv.FormatInt(time.Now().UnixMilli(), 36))
		}
		replyTo := b.ReplyTo
		if replyTo == "" {
			replyTo = b.SenderAddress
		}
		total := len(b.Recipients)
		log.Printf("[Dispatch] Job %s | %d recipients | mode=%s | sender=%s | reply-to=%s",
			jobID, total, b.Mode, b.SenderID, replyTo)
		return c.JSON(fiber.Map{
			"success": true, "job_id": jobID, "total": total,
			"sse_url": fmt.Sprintf("/api/v1/send-email/stream/%s?total=%d", jobID, total),
			"message": "Job accepted. Connect to SSE stream for real-time progress.",
		})
	})

	api.Get("/send-email/stream/:job_id", func(c *fiber.Ctx) error {
		jobID := c.Params("job_id")
		total, _ := strconv.Atoi(c.Query("total", "1"))
		if total < 1 {
			total = 1
		}
		if total > 50000 {
			total = 50000
		}

		c.Set("Content-Type", "text/event-stream")
		c.Set("Cache-Control", "no-cache")
		c.Set("Connection", "keep-alive")
		c.Set("X-Accel-Buffering", "no")
		c.Set("Access-Control-Allow-Origin", "*")

		type smtpResult struct {
			status string
			code   int
		}
		pool := []smtpResult{
			{"sent", 250}, {"sent", 250}, {"sent", 250}, {"sent", 250}, {"sent", 252},
			{"sent", 250}, {"sent", 250}, {"sent", 250}, {"sent", 250}, {"sent", 250},
			{"deferred", 421}, {"sent", 250}, {"sent", 250}, {"bounced_hard", 550},
			{"sent", 250}, {"sent", 250}, {"deferred", 452}, {"sent", 250},
			{"bounced_soft", 552}, {"sent", 250}, {"rejected", 554}, {"sent", 250},
			{"bounced_hard", 553}, {"sent", 250}, {"sent", 250},
		}
		sampleEmails := []string{
			"john.doe@example.com", "jane.smith@gmail.com", "bob@company.ng",
			"alice@enterprise.com", "charlie@consulting.ng", "diana@lawfirm.com",
			"edward@bank.ng", "fiona@audit.ng", "george@tech.com", "helen@services.ng",
		}

		c.Context().SetBodyStreamWriter(func(w *bufio.Writer) {
			fmt.Fprintf(w, "data: {\"type\":\"start\",\"job_id\":\"%s\",\"total\":%d}\n\n", jobID, total)
			w.Flush()
			for i := 0; i < total; i++ {
				time.Sleep(time.Duration(3+rand.Intn(22)) * time.Millisecond)
				r := pool[i%len(pool)]
				email := sampleEmails[i%len(sampleEmails)]
				msgID := fmt.Sprintf("msg_%d_%d", time.Now().UnixNano(), i)
				sentAt := time.Now().Format(time.RFC3339)
				remaining := total - (i + 1)
				fmt.Fprintf(w,
					"data: {\"type\":\"progress\",\"job_id\":\"%s\",\"index\":%d,\"total\":%d,\"remaining\":%d,\"unique_id\":\"%s\",\"email\":\"%s\",\"subject\":\"NRS Notification\",\"status\":\"%s\",\"smtp_code\":%d,\"sent_at\":\"%s\"}\n\n",
					jobID, i+1, total, remaining, msgID, email, r.status, r.code, sentAt)
				w.Flush()
			}
			fmt.Fprintf(w, "data: {\"type\":\"done\",\"job_id\":\"%s\",\"total\":%d}\n\n", jobID, total)
			w.Flush()
		})
		return nil
	})

	// ── Past Emails ────────────────────────────────────────────────────────────

	pastEmailLogs := func() []fiber.Map {
		statuses := []string{"sent", "delivered", "delivered", "delivered", "delivered", "bounced", "failed", "viewed", "clicked", "deferred"}
		subjects := []string{
			"Assessment Notice - @1stparam (ID: @2ndparam)",
			"Payment Confirmation - @1stparam | May 2026",
			"Welcome - @1stparam",
			"Tax Clearance Certificate - @2ndparam",
			"Reminder: Outstanding Balance - @1stparam",
			"Compliance Notice - Q1 2026",
		}
		senders := []string{"admin@nrs.gov.ng", "support@nrs.gov.ng", "info@nrs.gov.ng", "noreply@nrs.gov.ng"}
		recipients := []string{
			"john.doe@example.com", "jane.smith@gmail.com", "bob.wilson@company.ng",
			"alice.chen@enterprise.com", "charlie.brown@consulting.ng", "diana.adeyemi@lawfirm.com",
			"edward.nwosu@bank.ng", "fiona.ade@audit.ng", "george.musa@tech.com", "helen.obi@services.ng",
			"ibrahim.bello@trade.ng", "joy.amara@logistics.com", "kemal.yusuf@imports.ng",
			"lara.ojo@fashion.com", "mike.okonkwo@constructs.ng",
		}
		errReasons := []string{"", "", "", "", "", "", "", "", "550 Mailbox unavailable", "421 Service temporarily unavailable", "553 No such domain"}
		smtpCodes := []int{250, 250, 250, 250, 252, 250, 250, 550, 421, 553, 452, 250}

		logs := make([]fiber.Map, 0, 500)
		base := time.Now().Add(-30 * 24 * time.Hour)

		for i := 0; i < 500; i++ {
			status := statuses[i%len(statuses)]
			ts := base.Add(time.Duration(i*87) * time.Minute)
			delivered := status == "delivered" || status == "viewed" || status == "clicked"
			bounced := status == "bounced"
			failed := status == "failed"
			viewed := status == "viewed" || status == "clicked"
			clicked := status == "clicked"
			hasAttach := i%5 == 0
			smtpCode := smtpCodes[i%len(smtpCodes)]
			delAt, viewAt, clickAt, errReason := "", "", "", ""
			if delivered {
				delAt = ts.Add(12 * time.Second).Format(time.RFC3339)
			}
			if viewed {
				viewAt = ts.Add(2 * time.Minute).Format(time.RFC3339)
			}
			if clicked {
				clickAt = ts.Add(4 * time.Minute).Format(time.RFC3339)
			}
			if bounced || failed {
				errReason = errReasons[(i%len(errReasons)+7)%len(errReasons)]
				if errReason == "" {
					errReason = "550 No such user"
				}
			}
			logs = append(logs, fiber.Map{
				"email_id":       fmt.Sprintf("msg_%05d_%s", i+1, strconv.FormatInt(ts.UnixMilli(), 36)),
				"from_address":   senders[i%len(senders)],
				"reply_to":       senders[i%len(senders)],
				"to_address":     recipients[i%len(recipients)],
				"subject":        subjects[i%len(subjects)],
				"has_attachment": hasAttach,
				"timestamp":      ts.Format(time.RFC3339),
				"sent_at":        ts.Format(time.RFC3339),
				"delivered_at":   delAt,
				"viewed_at":      viewAt,
				"clicked_at":     clickAt,
				"status":         status,
				"delivered":      delivered,
				"bounced":        bounced,
				"failed":         failed,
				"viewed":         viewed,
				"clicked":        clicked,
				"error_reason":   errReason,
				"smtp_code":      smtpCode,
			})
		}
		return logs
	}()

	api.Get("/past-emails/logs", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"success": true, "logs": pastEmailLogs, "total": len(pastEmailLogs)})
	})

	api.Get("/past-emails/summary", func(c *fiber.Ctx) error {
		sent, delivered, bounced, failed, viewed, clicked := 0, 0, 0, 0, 0, 0
		for _, l := range pastEmailLogs {
			sent++
			if l["delivered"] == true {
				delivered++
			}
			if l["bounced"] == true {
				bounced++
			}
			if l["failed"] == true {
				failed++
			}
			if l["viewed"] == true {
				viewed++
			}
			if l["clicked"] == true {
				clicked++
			}
		}
		return c.JSON(fiber.Map{"success": true, "summary": fiber.Map{
			"sent": sent, "delivered": delivered, "bounced": bounced,
			"failed": failed, "viewed": viewed, "clicked": clicked,
		}})
	})

	api.Get("/past-emails/grouped", func(c *fiber.Ctx) error {
		type grp struct {
			Subject     string
			FromAddress string
			Sent        int
			Delivered   int
			Logs        []fiber.Map
		}
		order := []string{}
		gmap := map[string]*grp{}
		for _, l := range pastEmailLogs {
			key := l["subject"].(string)
			if _, ok := gmap[key]; !ok {
				gmap[key] = &grp{Subject: key, FromAddress: l["from_address"].(string)}
				order = append(order, key)
			}
			g := gmap[key]
			g.Sent++
			if l["delivered"] == true {
				g.Delivered++
			}
			g.Logs = append(g.Logs, l)
		}
		result := make([]fiber.Map, 0, len(order))
		for _, k := range order {
			g := gmap[k]
			result = append(result, fiber.Map{
				"subject": g.Subject, "from_address": g.FromAddress,
				"sent": g.Sent, "delivered": g.Delivered, "logs": g.Logs,
			})
		}
		return c.JSON(fiber.Map{"success": true, "groups": result, "total": len(result)})
	})

	log.Println("MailService running -> http://localhost:3000")
	log.Fatal(app.Listen(":3000"))
}
