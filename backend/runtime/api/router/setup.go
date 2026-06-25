// Package http is the HTTP wiring for the api runtime. Mirroring the reference
// architecture, it is the one place that knows the full route table AND the seam
// that composes each slice's pure use-case from infrastructure adapters: the
// composition root (runtime/api/main.go) opens + wraps the raw connections and
// hands them in via Deps, then Setup constructs the repos, cache adapters, JWT
// service, SSO + session adapters, auth middleware, and per-action use-cases,
// registering each onto its URL path.
package http

import (
	"context"
	"strings"
	"time"

	"email-service-app/business/identity/accountdelete"
	accountdeletehttp "email-service-app/business/identity/accountdelete/http"
	"email-service-app/business/identity/invite"
	invitehttp "email-service-app/business/identity/invite/http"
	"email-service-app/business/identity/logout"
	logouthttp "email-service-app/business/identity/logout/http"
	"email-service-app/business/identity/profileupdate"
	profileupdatehttp "email-service-app/business/identity/profileupdate/http"
	"email-service-app/business/identity/refresh"
	refreshhttp "email-service-app/business/identity/refresh/http"
	"email-service-app/business/identity/ssocallback"
	ssocallbackhttp "email-service-app/business/identity/ssocallback/http"
	"email-service-app/business/identity/ssoinitiate"
	ssoinitiatehttp "email-service-app/business/identity/ssoinitiate/http"

	smtpget "email-service-app/business/smtpcredential/get"
	smtpgethttp "email-service-app/business/smtpcredential/get/http"
	"email-service-app/business/smtpcredential/testandadd"
	testandaddhttp "email-service-app/business/smtpcredential/testandadd/http"
	smtpupdate "email-service-app/business/smtpcredential/update"
	smtpupdatehttp "email-service-app/business/smtpcredential/update/http"

	"email-service-app/business/template/create"
	createhttp "email-service-app/business/template/create/http"
	"email-service-app/business/template/get"
	gethttp "email-service-app/business/template/get/http"
	"email-service-app/business/template/list"
	listhttp "email-service-app/business/template/list/http"
	"email-service-app/business/template/preview"
	previewhttp "email-service-app/business/template/preview/http"
	"email-service-app/business/template/querydetails"
	querydetailshttp "email-service-app/business/template/querydetails/http"
	"email-service-app/business/template/remove"
	removehttp "email-service-app/business/template/remove/http"
	"email-service-app/business/template/update"
	updatehttp "email-service-app/business/template/update/http"

	"email-service-app/business/send/dispatch"
	dispatchhttp "email-service-app/business/send/dispatch/http"
	"email-service-app/business/send/listsenders"
	listsendershttp "email-service-app/business/send/listsenders/http"
	"email-service-app/business/send/resolvebytaxids"
	resolvebytaxidshttp "email-service-app/business/send/resolvebytaxids/http"
	"email-service-app/business/send/resolvetaxpayers"
	resolvetaxpayershttp "email-service-app/business/send/resolvetaxpayers/http"
	"email-service-app/business/send/searchrecipients"
	searchrecipientshttp "email-service-app/business/send/searchrecipients/http"
	"email-service-app/business/send/taxpayerfilters"
	taxpayerfiltershttp "email-service-app/business/send/taxpayerfilters/http"
	"email-service-app/business/send/uploadattachments"
	uploadattachmentshttp "email-service-app/business/send/uploadattachments/http"

	campaignget "email-service-app/business/campaign/get"
	campaigngethttp "email-service-app/business/campaign/get/http"
	campaignlist "email-service-app/business/campaign/list"
	campaignlisthttp "email-service-app/business/campaign/list/http"
	dashemailaddresses "email-service-app/business/dashboard/emailaddresses"
	dashemailaddresseshttp "email-service-app/business/dashboard/emailaddresses/http"
	dasheventlogs "email-service-app/business/dashboard/eventlogs"
	dasheventlogshttp "email-service-app/business/dashboard/eventlogs/http"
	dashmetrics "email-service-app/business/dashboard/metrics"
	dashmetricshttp "email-service-app/business/dashboard/metrics/http"
	deliverabilitylist "email-service-app/business/deliverability/list"
	deliverabilitylisthttp "email-service-app/business/deliverability/list/http"
	pastemailsgrouped "email-service-app/business/pastemails/grouped"
	pastemailsgroupedhttp "email-service-app/business/pastemails/grouped/http"
	pastemailslogs "email-service-app/business/pastemails/logs"
	pastemailslogshttp "email-service-app/business/pastemails/logs/http"
	pastemailssummary "email-service-app/business/pastemails/summary"
	pastemailssummaryhttp "email-service-app/business/pastemails/summary/http"

	"email-service-app/business/_cores/ports"
	auditlist "email-service-app/business/audit/list"
	auditlisthttp "email-service-app/business/audit/list/http"
	recentlycontactedlist "email-service-app/business/recentlycontacted/list"
	recentlycontactedlisthttp "email-service-app/business/recentlycontacted/list/http"
	senderslist "email-service-app/business/senders/list"
	senderslisthttp "email-service-app/business/senders/list/http"

	// CRM (mini-CRM): contacts + notes + activity timeline.
	activitylist "email-service-app/business/crm/activity/list"
	activitylisthttp "email-service-app/business/crm/activity/list/http"
	contactscreate "email-service-app/business/crm/contacts/create"
	contactscreatehttp "email-service-app/business/crm/contacts/create/http"
	contactsget "email-service-app/business/crm/contacts/get"
	contactsgethttp "email-service-app/business/crm/contacts/get/http"
	contactsimport "email-service-app/business/crm/contacts/importcsv"
	contactsimporthttp "email-service-app/business/crm/contacts/importcsv/http"
	contactslist "email-service-app/business/crm/contacts/list"
	contactslisthttp "email-service-app/business/crm/contacts/list/http"
	contactsremove "email-service-app/business/crm/contacts/remove"
	contactsremovehttp "email-service-app/business/crm/contacts/remove/http"
	contactsupdate "email-service-app/business/crm/contacts/update"
	contactsupdatehttp "email-service-app/business/crm/contacts/update/http"
	notescreate "email-service-app/business/crm/notes/create"
	notescreatehttp "email-service-app/business/crm/notes/create/http"
	noteslist "email-service-app/business/crm/notes/list"
	noteslisthttp "email-service-app/business/crm/notes/list/http"
	notesremove "email-service-app/business/crm/notes/remove"
	notesremovehttp "email-service-app/business/crm/notes/remove/http"

	// CRM: tag catalogue + saved audiences (segments).
	segmentscontacts "email-service-app/business/crm/segments/contacts"
	segmentscontactshttp "email-service-app/business/crm/segments/contacts/http"
	segmentscreate "email-service-app/business/crm/segments/create"
	segmentscreatehttp "email-service-app/business/crm/segments/create/http"
	segmentsget "email-service-app/business/crm/segments/get"
	segmentsgethttp "email-service-app/business/crm/segments/get/http"
	segmentslist "email-service-app/business/crm/segments/list"
	segmentslisthttp "email-service-app/business/crm/segments/list/http"
	segmentsremove "email-service-app/business/crm/segments/remove"
	segmentsremovehttp "email-service-app/business/crm/segments/remove/http"
	segmentsupdate "email-service-app/business/crm/segments/update"
	segmentsupdatehttp "email-service-app/business/crm/segments/update/http"
	tagscreate "email-service-app/business/crm/tags/create"
	tagscreatehttp "email-service-app/business/crm/tags/create/http"
	tagslist "email-service-app/business/crm/tags/list"
	tagslisthttp "email-service-app/business/crm/tags/list/http"
	tagsremove "email-service-app/business/crm/tags/remove"
	tagsremovehttp "email-service-app/business/crm/tags/remove/http"
	tagsupdate "email-service-app/business/crm/tags/update"
	tagsupdatehttp "email-service-app/business/crm/tags/update/http"

	// Support desk (customer-service ticketing) + comment threads.
	commentscreate "email-service-app/business/support/comments/create"
	commentscreatehttp "email-service-app/business/support/comments/create/http"
	commentslist "email-service-app/business/support/comments/list"
	commentslisthttp "email-service-app/business/support/comments/list/http"
	ticketscreate "email-service-app/business/support/tickets/create"
	ticketscreatehttp "email-service-app/business/support/tickets/create/http"
	ticketsget "email-service-app/business/support/tickets/get"
	ticketsgethttp "email-service-app/business/support/tickets/get/http"
	ticketslist "email-service-app/business/support/tickets/list"
	ticketslisthttp "email-service-app/business/support/tickets/list/http"
	ticketsstats "email-service-app/business/support/tickets/stats"
	ticketsstathttp "email-service-app/business/support/tickets/stats/http"
	ticketsupdate "email-service-app/business/support/tickets/update"
	ticketsupdatehttp "email-service-app/business/support/tickets/update/http"

	// Multi-channel send (SMS/RCS) + channel-aware template listing.
	sendmessages "email-service-app/business/send/messages"
	sendmessageshttp "email-service-app/business/send/messages/http"
	sendmessage "email-service-app/business/send/sendmessage"
	sendmessagehttp "email-service-app/business/send/sendmessage/http"
	listbychannel "email-service-app/business/template/listbychannel"
	listbychannelhttp "email-service-app/business/template/listbychannel/http"

	rwrap "email-service-app/infrastructure/cache/redis/wrapper"
	"email-service-app/infrastructure/claims"
	"email-service-app/infrastructure/claims/useclaims"
	"email-service-app/infrastructure/config"
	"email-service-app/infrastructure/database/postgres/repositories"
	pwrap "email-service-app/infrastructure/database/postgres/wrapper"
	utils "email-service-app/infrastructure/helpers"
	"email-service-app/infrastructure/internal_services/audit_log"
	"email-service-app/infrastructure/internal_services/jwt_service"
	"email-service-app/infrastructure/internal_services/session"
	"email-service-app/infrastructure/internal_services/smtp"
	"email-service-app/infrastructure/internal_services/sse"
	"email-service-app/infrastructure/internal_services/sso"
	"email-service-app/infrastructure/internal_services/template_cache"
	"email-service-app/infrastructure/internal_services/tracking"
	"email-service-app/infrastructure/middleware/auth"
	qwrap "email-service-app/infrastructure/queue/rabbitmq/wrapper"
	swrap "email-service-app/infrastructure/storage/objstore/wrapper"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

// Deps carries the wrapped infrastructure connections the routes are composed
// from. The composition root fills this in; Setup builds the adapters and
// use-cases from it.
type Deps struct {
	Cfg    *config.Configuration
	DB     *pwrap.DB
	Cache  *rwrap.Cache
	Queue  *qwrap.Bus
	Store  *swrap.Storage
	Logger *zap.Logger
}

// Setup composes the adapters + use-cases from Deps and registers the health
// probe, the SSO/auth routes, the authenticated profile routes, and the
// authenticated template routes.
func Setup(app *fiber.App, d Deps) {
	// ── Adapters (infrastructure provides the business-owned ports) ───────────
	// Repos take the raw gorm handle, reached through the wrapper's embedded DB.
	tplRepo := repositories.NewTemplateRepo(d.DB.DB)
	tplCache := template_cache.New(d.Cache)
	userRepo := repositories.NewUserRepo(d.DB.DB)
	smtpCredRepo := repositories.NewSmtpCredentialRepo(d.DB.DB)
	smtpSvc := smtp.New(d.Logger)

	// Send-email adapters. smtpCredRepo doubles as the SenderRepo port; tracking
	// holds the public base URL (for pixel/click URLs) + DB; sse relays worker
	// progress over Redis.
	campaignRepo := repositories.NewCampaignRepo(d.DB.DB)
	emailLogRepo := repositories.NewEmailLogRepo(d.DB.DB)
	recipientRepo := repositories.NewRecipientRepo(d.DB.DB)
	taxpayerRepo := repositories.NewTaxpayerRepo(d.DB.DB)
	attachmentRepo := repositories.NewAttachmentRepo(d.DB.DB)
	// Same suppression-ledger repo the worker writes failures through; here the admin
	// Email Deliverability page reads it back (the List read port).
	deliverabilityRepo := repositories.NewEmailDeliverabilityRepo(d.DB.DB)
	trackingSvc := tracking.New(d.DB.DB, d.Cfg.App.URL, d.Logger)
	sseSvc := sse.New(d.Cache.Client, d.Logger)

	// Audit trail — the cross-cutting best-effort writer (attached to mutating
	// routes via auditAction below) plus the read repo behind the superadmin-only
	// audit view.
	auditWriter := audit_log.New(d.DB.DB)
	auditRepo := repositories.NewAuditRepo(d.DB.DB)

	// recently_contacted — one adapter, two ports: the dispatch path writes it
	// (Touch per recipient) and the authenticated list view reads it back.
	recentlyContactedRepo := repositories.NewRecentlyContactedRepo(d.DB.DB)

	// senders directory — one adapter, two ports: the credential-create path
	// mirrors each SMTP credential into it (Mirror) and the office-scoped,
	// channel-filtered picker reads it back (List).
	sendersRepo := repositories.NewSendersRepo(d.DB.DB)

	// CRM + support-desk + multi-channel-send adapters. The contact repo doubles
	// as the segment-membership resolver; the activity repo is the optional
	// ActivityRecorder threaded through contact/note/ticket writes; the message-log
	// repo is the SMS/RCS sibling of the email-log repo.
	contactRepo := repositories.NewContactRepo(d.DB.DB)
	noteRepo := repositories.NewNoteRepo(d.DB.DB)
	tagRepo := repositories.NewTagRepo(d.DB.DB)
	segmentRepo := repositories.NewSegmentRepo(d.DB.DB)
	activityRepo := repositories.NewActivityRepo(d.DB.DB)
	ticketRepo := repositories.NewTicketRepo(d.DB.DB)
	ticketCommentRepo := repositories.NewTicketCommentRepo(d.DB.DB)
	messageLogRepo := repositories.NewMessageLogRepo(d.DB.DB)

	jwtSvc := jwt_service.NewService(
		d.Cfg.JWT.AccessSecret, d.Cfg.JWT.RefreshSecret,
		d.Cfg.JWT.AccessExpiry, d.Cfg.JWT.RefreshExpiry,
	)

	// SSO (WSO2) + session (JWT+Redis) adapters back the identity flows.
	ssoSvc := sso.New(sso.Config{
		IssuerURL:    d.Cfg.SSO.IssuerURL,
		AuthURL:      d.Cfg.SSO.AuthURL,
		TokenURL:     d.Cfg.SSO.TokenURL,
		UserInfoURL:  d.Cfg.SSO.UserInfoURL,
		LogoutURL:    d.Cfg.SSO.LogoutURL,
		ClientID:     d.Cfg.SSO.ClientID,
		ClientSecret: d.Cfg.SSO.ClientSecret,
		CallbackURL:  d.Cfg.SSO.CallbackURL,
		Scopes:       d.Cfg.SSO.Scopes,
	}, d.Logger)
	sessions := session.New(jwtSvc, d.Cache, d.Cfg.Redis.AccessTokenTTL, d.Cfg.Redis.RefreshTokenTTL, d.Logger)

	// ── Office-id gate (config_allowed_officeids) ─────────────────────────────
	// Ensure the configured set exists, then load it back to build the gate. On a
	// read error (or an empty table) fall back to the env-configured set, so a
	// transient DB hiccup degrades to the configured offices rather than an empty
	// (fail-open) gate. The migrator Ensures this too; doing it here keeps the api
	// self-sufficient when booted against an already-migrated DB.
	allowedRepo := repositories.NewAllowedOfficeRepo(d.DB.DB)
	if err := allowedRepo.Ensure(context.Background(), d.Cfg.Claims.AllowedOffices); err != nil {
		d.Logger.Warn("ensure allowed offices failed", zap.Error(err))
	}
	offices, err := allowedRepo.List(context.Background())
	if err != nil || len(offices) == 0 {
		offices = d.Cfg.Claims.AllowedOffices
	}
	officeGate := claims.NewGate(offices)

	// The auth middleware reads the raw redis client off the cache wrapper and
	// enforces the office gate when OFFICE_GATE_ENABLED is set.
	authMw := auth.New(&auth.Config{
		JWTService:  jwtSvc,
		Redis:       d.Cache.Client,
		Gate:        officeGate,
		GateEnabled: d.Cfg.Claims.GateEnabled,
	})

	// Dev-mode flips the SSO flows into the WSO2-skipping bypass.
	devMode := d.Cfg.App.Mode == "development"

	api := app.Group("/api/v1")

	// Health — always public, always ok (liveness: the process is up).
	api.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"success": true, "status": "ok"})
	})

	// Readiness — public, but unlike /health it gates on the critical backing
	// services (Postgres + Redis) and returns 503 when one is unreachable, so an
	// orchestrator can hold traffic until the service can actually serve. Mirrors
	// debt-mgt-service's PG-ping readiness probe, extended with the Redis ping the
	// auth/session layer depends on.
	api.Get("/readyz", func(c *fiber.Ctx) error {
		ctx, cancel := context.WithTimeout(c.UserContext(), 2*time.Second)
		defer cancel()

		checks := fiber.Map{}
		ready := true

		if sqlDB, derr := d.DB.DB.DB(); derr != nil || sqlDB.PingContext(ctx) != nil {
			checks["postgres"] = "down"
			ready = false
		} else {
			checks["postgres"] = "ok"
		}

		if d.Cache != nil && d.Cache.Client != nil {
			if rerr := d.Cache.Client.Ping(ctx).Err(); rerr != nil {
				checks["redis"] = "down"
				ready = false
			} else {
				checks["redis"] = "ok"
			}
		}

		statusText := "ready"
		code := fiber.StatusOK
		if !ready {
			statusText = "not ready"
			code = fiber.StatusServiceUnavailable
		}
		return c.Status(code).JSON(fiber.Map{"success": ready, "status": statusText, "checks": checks})
	})

	// ── Auth (identity) ───────────────────────────────────────────────────────
	// Public SSO + refresh; paths mirror the original /api/v1/auth group exactly.
	authPub := api.Group("/auth")
	authPub.Get("/sso/initiate", ssoinitiatehttp.Handler(ssoinitiate.UseCase{
		SSO: ssoSvc, Sessions: sessions, DevMode: devMode,
	}))
	authPub.Get("/sso/callback", ssocallbackhttp.Handler(ssocallback.UseCase{
		Users: userRepo, SSO: ssoSvc, Sessions: sessions, DevMode: devMode,
	}))
	authPub.Post("/token/refresh", refreshhttp.Handler(refresh.UseCase{
		Users: userRepo, Sessions: sessions,
	}))

	// Dev/test sign-in bypass — issues a signed access+refresh pair for the seeded
	// test user WITHOUT WSO2, returned in the JSON body (no cookies). Gated on
	// App.DevLogin (DEV_LOGIN_ENABLED, default on) so it can be disabled in prod.
	// This is the "skip sign-in" path the FE login page offers for local/demo use;
	// the issued token carries the test user's office_id, so it clears the gate.
	if d.Cfg.App.DevLogin {
		authPub.Post("/dev-login", func(c *fiber.Ctx) error {
			ctx := c.UserContext()
			user, ferr := userRepo.FindFirst(ctx)
			if ferr != nil {
				return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
					"success": false,
					"message": "No test user available. Seed the database (SEED_DATA=true) first.",
				})
			}

			// Coverage simulation (dev-only): the seeded test user is NATIONAL/office 2,
			// but the office-scoping logic needs all three coverage modes exercised. An
			// optional JSON body lets the tester impersonate any posting WITHOUT
			// re-seeding — {"coverage":"REGIONAL","regional_offices":[78,90,178]} or
			// {"coverage":"OFFICE","office_id":79}. An absent/empty body keeps the seed
			// defaults. These ride straight into the issued token's claims.
			var sim struct {
				Coverage        string `json:"coverage"`
				OfficeID        int    `json:"office_id"`
				RegionalOffices []int  `json:"regional_offices"`
			}
			_ = c.BodyParser(&sim) // tolerate an empty/absent body — overrides are optional
			switch strings.ToUpper(strings.TrimSpace(sim.Coverage)) {
			case claims.CoverageNational:
				user.OfficeCoverage = claims.CoverageNational
			case claims.CoverageRegional:
				user.OfficeCoverage = claims.CoverageRegional
			case claims.CoverageOffice:
				user.OfficeCoverage = claims.CoverageOffice
			}
			if sim.OfficeID > 0 {
				user.OfficeID = sim.OfficeID
			}
			if len(sim.RegionalOffices) > 0 {
				ro := make([]int, 0, len(sim.RegionalOffices))
				for _, id := range sim.RegionalOffices {
					if id > 0 {
						ro = append(ro, id)
					}
				}
				user.RegionalOffices = ro
			}

			access, refreshTok, expiresAt, ierr := sessions.Issue(ctx, user)
			if ierr != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
					"success": false,
					"message": "Could not issue session tokens.",
				})
			}
			return c.JSON(fiber.Map{
				"success":       true,
				"access_token":  access,
				"refresh_token": refreshTok,
				"expires_at":    expiresAt.Format(time.RFC3339),
				"token_type":    "Bearer",
				"user": fiber.Map{
					"id":               user.ID,
					"name":             user.Name,
					"email":            user.Email,
					"rank":             user.Rank,
					"is_head":          user.IsHead,
					"unit":             user.Unit,
					"tax_office":       user.TaxOffice,
					"is_superadmin":    user.IsSuperAdmin,
					"office_id":        user.OfficeID,
					"coverage":         user.OfficeCoverage,
					"regional_offices": user.RegionalOffices,
				},
			})
		})
	}

	// Protected auth — requires a valid access token.
	authSec := api.Group("/auth", authMw)
	authSec.Post("/logout", logouthttp.Handler(logout.UseCase{Sessions: sessions}))
	authSec.Get("/is-superadmin", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"success": true, "is_superadmin": utils.GetIsSuperAdmin(c)})
	})

	// ── Profile / nav / contact (identity, authenticated) ─────────────────────
	// GET reads straight from the JWT claims on the request; writes go to the DB.
	api.Get("/profile", authMw, func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"success": true,
			"data": fiber.Map{
				"id":            utils.GetUserID(c),
				"name":          utils.GetUserName(c),
				"email":         utils.GetUserEmail(c),
				"rank":          utils.GetUserRank(c),
				"is_head":       utils.GetUserIsHead(c),
				"unit":          utils.GetUserUnit(c),
				"tax_office":    utils.GetUserTaxOffice(c),
				"is_superadmin": utils.GetIsSuperAdmin(c),
				"ir_no":         utils.GetUserIRNo(c),
			},
		})
	})
	api.Post("/contact", authMw, func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"success": true, "message": "Message received"})
	})
	api.Get("/nav/profile", authMw, func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"success": true,
			"user":    fiber.Map{"name": utils.GetUserName(c), "email": utils.GetUserEmail(c)},
		})
	})
	api.Put("/profile/update", authMw, auditAction(auditWriter, "profile.update"), profileupdatehttp.Handler(profileupdate.UseCase{Users: userRepo}))
	api.Post("/profile/invite", authMw, auditAction(auditWriter, "user.invite"), invitehttp.Handler(invite.UseCase{Users: userRepo, Sessions: sessions}))
	api.Delete("/profile/delete", authMw, auditAction(auditWriter, "account.delete"), accountdeletehttp.Handler(accountdelete.UseCase{Users: userRepo, Sessions: sessions}))

	// ── Templates — authenticated. Paths mirror the original /api/v1/templates
	// group exactly.
	t := api.Group("/templates", authMw)
	// Meta endpoints first — static paths registered ahead of the /:id param route:
	// the merge-field metadata for the editor and the sample-data preview. Both are
	// pure computation (no repo) and return plain JSON, matching the legacy mock.
	t.Get("/meta/query-details", querydetailshttp.Handler(querydetails.UseCase{}))
	t.Post("/preview", previewhttp.Handler(preview.UseCase{}))
	t.Get("/", listhttp.Handler(list.UseCase{Repo: tplRepo}))
	// Channel-aware listing for the multi-channel composer (email/sms/rcs). Static
	// path, so it MUST register ahead of the /:id param route below.
	t.Get("/by-channel", listbychannelhttp.Handler(listbychannel.UseCase{Repo: tplRepo}))
	t.Get("/:id", gethttp.Handler(get.UseCase{Repo: tplRepo, Cache: tplCache}))
	t.Post("/", auditAction(auditWriter, "template.create"), createhttp.Handler(create.UseCase{Repo: tplRepo, MaxUserTemplates: d.Cfg.Template.MaxUserTemplates}))
	t.Put("/:id", auditAction(auditWriter, "template.update"), updatehttp.Handler(update.UseCase{Repo: tplRepo, Cache: tplCache}))
	t.Delete("/:id", auditAction(auditWriter, "template.delete"), removehttp.Handler(remove.UseCase{Repo: tplRepo, Cache: tplCache}))

	// ── Email addresses (smtp credentials) — authenticated. Paths mirror the
	// original /api/v1/dashboard/email-addresses management group. The plain
	// GET (top-senders list) belongs to the dashboard/stats domain and is wired
	// there, not here.
	ea := api.Group("/dashboard/email-addresses", authMw)
	ea.Post("/test-and-add", auditAction(auditWriter, "email_address.add"), testandaddhttp.Handler(testandadd.UseCase{Repo: smtpCredRepo, Tester: smtpSvc, Directory: sendersRepo}))
	ea.Get("/:id", smtpgethttp.Handler(smtpget.UseCase{Repo: smtpCredRepo}))
	ea.Put("/:id", auditAction(auditWriter, "email_address.update"), smtpupdatehttp.Handler(smtpupdate.UseCase{Repo: smtpCredRepo, Tester: smtpSvc}))

	// ── Dashboard stats — authenticated. Paths mirror the original /api/v1/dashboard
	// group. NOTE: GET /dashboard/email-addresses here is the top-senders WIDGET; the
	// management CRUD for the same prefix lives in the ea group above (under /:id),
	// exactly the legacy split between registerStatsRoutes and registerSmtpCredRoutes.
	// Distinct path depths mean the two never collide regardless of registration order.
	dash := api.Group("/dashboard", authMw)
	dash.Get("/metrics", dashmetricshttp.Handler(dashmetrics.UseCase{Logs: emailLogRepo}))
	dash.Get("/email-addresses", dashemailaddresseshttp.Handler(dashemailaddresses.UseCase{Senders: smtpCredRepo}))
	dash.Get("/user-profile", func(c *fiber.Ctx) error {
		// Reads straight from the JWT claims in Fiber locals — no DB round-trip.
		// Deliberately omits id / is_superadmin / ir_no (legacy parity).
		return c.JSON(fiber.Map{
			"success": true,
			"data": fiber.Map{
				"name":       utils.GetUserName(c),
				"email":      utils.GetUserEmail(c),
				"rank":       utils.GetUserRank(c),
				"is_head":    utils.GetUserIsHead(c),
				"unit":       utils.GetUserUnit(c),
				"tax_office": utils.GetUserTaxOffice(c),
			},
		})
	})
	dash.Get("/event-logs", dasheventlogshttp.Handler(dasheventlogs.UseCase{Logs: emailLogRepo}))

	// ── Past emails — authenticated. Paths mirror the original /api/v1/past-emails
	// group: three projections of the same newest-first log listing, now scoped to
	// the caller's reachable offices (coverage) rather than just their own rows.
	pe := api.Group("/past-emails", authMw)
	pe.Get("/logs", pastemailslogshttp.Handler(pastemailslogs.UseCase{Logs: emailLogRepo}))
	pe.Get("/summary", pastemailssummaryhttp.Handler(pastemailssummary.UseCase{Logs: emailLogRepo}))
	pe.Get("/grouped", pastemailsgroupedhttp.Handler(pastemailsgrouped.UseCase{Logs: emailLogRepo}))

	// ── Email deliverability — authenticated. The suppression ledger behind the admin
	// page: one page of failed-address rows (newest failure first), searchable by email
	// OR recipient id. Globally keyed by address (no office column), so this read carries
	// no coverage scope; suppress_threshold rides the envelope so the FE can explain
	// which rows are badged dead.
	api.Get("/deliverability", authMw, deliverabilitylisthttp.Handler(deliverabilitylist.UseCase{Ledger: deliverabilityRepo}))

	// ── Senders directory — authenticated. The unified, office-scoped sender
	// picker across every channel; ?channel=&provider= select the smtp / mailgun /
	// sms / rcs view. Distinct from the legacy /send-email/senders (SMTP-credential
	// list); this reads the senders table that the credential-create path mirrors
	// into, scoped by the caller's coverage.
	api.Get("/senders", authMw, senderslisthttp.Handler(senderslist.UseCase{Repo: sendersRepo}))

	// ── Campaigns — authenticated. Paths mirror the original /api/v1/campaigns
	// group: a paginated list + a single fetch (no ownership check, legacy parity).
	camp := api.Group("/campaigns", authMw)
	camp.Get("/", campaignlisthttp.Handler(campaignlist.UseCase{Repo: campaignRepo}))
	camp.Get("/:id", campaigngethttp.Handler(campaignget.UseCase{Repo: campaignRepo}))

	// ── Send-email — authenticated. Paths mirror the original /api/v1/send-email
	// group. The dispatch use-case is the producer half of the send pipeline; the
	// worker runtime is the consumer. (Legacy per-route dispatch rate limiting is
	// deferred with the rest of the rate-limit middleware.)
	se := api.Group("/send-email", authMw)
	se.Get("/senders", listsendershttp.Handler(listsenders.UseCase{Senders: smtpCredRepo}))
	se.Get("/search-recipients", searchrecipientshttp.Handler(searchrecipients.UseCase{Recipients: recipientRepo}))
	// Taxpayer audience-builder: filter options for the dropdowns, then resolve a
	// (office multi-select / state / TIN / free-text) filter into recipients. Reads
	// the local taxpayer cache — no cross-DB hit on the request path.
	se.Get("/taxpayer-filters", taxpayerfiltershttp.Handler(taxpayerfilters.UseCase{Taxpayers: taxpayerRepo}))
	se.Get("/taxpayers", resolvetaxpayershttp.Handler(resolvetaxpayers.UseCase{Taxpayers: taxpayerRepo}))
	se.Post("/taxpayers/by-taxids", resolvebytaxidshttp.Handler(resolvebytaxids.UseCase{Taxpayers: taxpayerRepo}))
	se.Post("/upload-attachments", uploadattachmentshttp.Handler(
		uploadattachments.UseCase{Store: d.Store, Attachments: attachmentRepo},
		d.Cfg.Attachment.MaxSizeBytes, d.Cfg.Attachment.MaxCount,
	))
	se.Post("/dispatch", auditAction(auditWriter, "send.dispatch"), dispatchhttp.Handler(dispatch.UseCase{
		Senders:     smtpCredRepo,
		Campaigns:   campaignRepo,
		Attachments: attachmentRepo,
		EmailLogs:   emailLogRepo,
		Queue:       d.Queue,
		Tracker:     trackingSvc,
		Contacts:    recentlyContactedRepo,
	}))

	// ── CRM — authenticated. The mini-CRM for NRS customer service: a searchable
	// contact book with note threads + an activity timeline, a tag catalogue, and
	// saved audiences (segments) that the multi-channel composer sends to. Mutating
	// routes are audited; contact/note writes also feed the activity recorder.
	crm := api.Group("/crm", authMw)
	crm.Get("/contacts", contactslisthttp.Handler(contactslist.UseCase{Repo: contactRepo}))
	crm.Post("/contacts", auditAction(auditWriter, "contact.create"), contactscreatehttp.Handler(contactscreate.UseCase{Repo: contactRepo, Activity: activityRepo}))
	crm.Post("/contacts/import", auditAction(auditWriter, "contact.import"), contactsimporthttp.Handler(contactsimport.UseCase{Repo: contactRepo}))
	crm.Get("/contacts/:id", contactsgethttp.Handler(contactsget.UseCase{Repo: contactRepo}))
	crm.Put("/contacts/:id", auditAction(auditWriter, "contact.update"), contactsupdatehttp.Handler(contactsupdate.UseCase{Repo: contactRepo, Activity: activityRepo}))
	crm.Delete("/contacts/:id", auditAction(auditWriter, "contact.delete"), contactsremovehttp.Handler(contactsremove.UseCase{Repo: contactRepo}))
	crm.Get("/contacts/:id/notes", noteslisthttp.Handler(noteslist.UseCase{Repo: noteRepo}))
	crm.Post("/contacts/:id/notes", auditAction(auditWriter, "note.create"), notescreatehttp.Handler(notescreate.UseCase{Repo: noteRepo, Activity: activityRepo}))
	crm.Get("/contacts/:id/activity", activitylisthttp.Handler(activitylist.UseCase{Reader: activityRepo}))
	crm.Delete("/notes/:id", auditAction(auditWriter, "note.delete"), notesremovehttp.Handler(notesremove.UseCase{Repo: noteRepo}))
	crm.Get("/tags", tagslisthttp.Handler(tagslist.UseCase{Repo: tagRepo}))
	crm.Post("/tags", auditAction(auditWriter, "tag.create"), tagscreatehttp.Handler(tagscreate.UseCase{Repo: tagRepo}))
	crm.Put("/tags/:id", auditAction(auditWriter, "tag.update"), tagsupdatehttp.Handler(tagsupdate.UseCase{Repo: tagRepo}))
	crm.Delete("/tags/:id", auditAction(auditWriter, "tag.delete"), tagsremovehttp.Handler(tagsremove.UseCase{Repo: tagRepo}))
	crm.Get("/segments", segmentslisthttp.Handler(segmentslist.UseCase{Repo: segmentRepo}))
	crm.Post("/segments", auditAction(auditWriter, "segment.create"), segmentscreatehttp.Handler(segmentscreate.UseCase{Repo: segmentRepo}))
	crm.Get("/segments/:id", segmentsgethttp.Handler(segmentsget.UseCase{Repo: segmentRepo}))
	crm.Get("/segments/:id/contacts", segmentscontactshttp.Handler(segmentscontacts.UseCase{Segments: segmentRepo, Contacts: contactRepo}))
	crm.Put("/segments/:id", auditAction(auditWriter, "segment.update"), segmentsupdatehttp.Handler(segmentsupdate.UseCase{Repo: segmentRepo}))
	crm.Delete("/segments/:id", auditAction(auditWriter, "segment.delete"), segmentsremovehttp.Handler(segmentsremove.UseCase{Repo: segmentRepo}))

	// ── Support desk — authenticated. Customer-service ticketing with SLA stamps,
	// reference numbers, and per-ticket comment threads (internal notes filtered).
	// The /tickets/stats queue-summary is a static path, so it MUST register ahead
	// of /tickets/:id; likewise /tickets/:id/comments sits under the param route.
	sup := api.Group("/support", authMw)
	sup.Get("/tickets/stats", ticketsstathttp.Handler(ticketsstats.UseCase{Repo: ticketRepo}))
	sup.Get("/tickets", ticketslisthttp.Handler(ticketslist.UseCase{Repo: ticketRepo}))
	sup.Post("/tickets", auditAction(auditWriter, "ticket.create"), ticketscreatehttp.Handler(ticketscreate.UseCase{Repo: ticketRepo, Activity: activityRepo}))
	sup.Get("/tickets/:id", ticketsgethttp.Handler(ticketsget.UseCase{Repo: ticketRepo}))
	sup.Put("/tickets/:id", auditAction(auditWriter, "ticket.update"), ticketsupdatehttp.Handler(ticketsupdate.UseCase{Repo: ticketRepo, Activity: activityRepo}))
	sup.Get("/tickets/:id/comments", commentslisthttp.Handler(commentslist.UseCase{Repo: ticketCommentRepo}))
	sup.Post("/tickets/:id/comments", auditAction(auditWriter, "comment.create"), commentscreatehttp.Handler(commentscreate.UseCase{Repo: ticketCommentRepo}))

	// ── Multi-channel send (SMS/RCS) — authenticated. The producer half of the
	// message pipeline: dispatch fans out one MessageJob per recipient onto the
	// message.send queue and returns the SSE URL the composer streams progress from
	// (the same /send-email/stream relay, keyed by job_id). The worker is the
	// consumer. GET /messages reads back a campaign's per-recipient message logs.
	sm := api.Group("/send-message", authMw)
	sm.Post("/dispatch", auditAction(auditWriter, "message.dispatch"), sendmessagehttp.Handler(sendmessage.UseCase{
		Campaigns:   campaignRepo,
		MessageLogs: messageLogRepo,
		Queue:       d.Queue,
	}))
	api.Get("/messages", authMw, sendmessageshttp.Handler(sendmessages.UseCase{Logs: messageLogRepo}))

	// ── Channel settings — authenticated. A read-only probe the settings page uses
	// to show which transports are configured (SMTP is always on; Mailgun/SMS/RCS
	// depend on env). Pure config read, no DB round-trip.
	api.Get("/settings/channels", authMw, func(c *fiber.Ctx) error {
		return utils.SendSuccess(c, fiber.Map{
			"email": fiber.Map{"smtp": true, "mailgun": d.Cfg.Mailgun.APIKey != "" && d.Cfg.Mailgun.Domain != ""},
			"sms":   fiber.Map{"configured": d.Cfg.SMS.APIURL != ""},
			"rcs":   fiber.Map{"configured": d.Cfg.RCS.APIURL != ""},
		})
	})

	// ── Audit trail — superadmin-only oversight view of every recorded action.
	// The mutating routes above feed this through auditAction; here it is read
	// back, newest-first, filterable by action prefix + actor.
	api.Get("/audit", authMw, auth.RequireSuperAdmin(),
		auditlisthttp.Handler(auditlist.UseCase{Repo: auditRepo}))

	// ── Recently contacted — each user's own newest-first contact history,
	// maintained by the dispatch path. Authenticated; scoped to the caller.
	api.Get("/recently-contacted", authMw,
		recentlycontactedlisthttp.Handler(recentlycontactedlist.UseCase{Repo: recentlyContactedRepo}))

	// ── SSE stream — registered on the bare app (NOT the bearer-auth group):
	// EventSource can't send an Authorization header, so the token rides as a
	// ?token= query param, verified by sseTokenAuth (dev mode skips it).
	app.Get("/api/v1/send-email/stream/:job_id", sseTokenAuth(jwtSvc, devMode), sse.StreamHandler(sseSvc))

	// ── Tracking — public open pixel + click redirect, called by recipients'
	// mail clients, so no auth.
	app.Get("/track-email/open", tracking.OpenHandler(trackingSvc))
	app.Get("/track-email/click", tracking.ClickHandler(trackingSvc))

	// ── Page routes (no server-side auth — JS handles 401 → redirect to /login).
	// Verbatim from the legacy server: the binary runs with CWD=/app and the
	// frontend/ tree is copied alongside it (see Dockerfile), so the same relative
	// "./frontend/..." paths resolve. Paired with the app.Static("/static",
	// "./frontend") mount in main.go, this keeps the backend serving the UI exactly
	// as before the runtime split.
	app.Get("/login", func(c *fiber.Ctx) error { return c.SendFile("./frontend/login/index.html") })
	app.Get("/", func(c *fiber.Ctx) error { return c.SendFile("./frontend/dashboard/index.html") })
	app.Get("/home", func(c *fiber.Ctx) error { return c.SendFile("./frontend/home/index.html") })
	app.Get("/contact", func(c *fiber.Ctx) error { return c.SendFile("./frontend/contact/index.html") })
	app.Get("/email-addresses", func(c *fiber.Ctx) error { return c.SendFile("./frontend/email-addresses/index.html") })
	app.Get("/saved-templates", func(c *fiber.Ctx) error { return c.SendFile("./frontend/saved-templates/index.html") })
	app.Get("/send-email", func(c *fiber.Ctx) error { return c.SendFile("./frontend/send-email/index.html") })
	app.Get("/profile", func(c *fiber.Ctx) error { return c.SendFile("./frontend/profile/index.html") })
	app.Get("/past-emails", func(c *fiber.Ctx) error { return c.SendFile("./frontend/past-emails/index.html") })
	app.Get("/email-deliverability", func(c *fiber.Ctx) error { return c.SendFile("./frontend/email-deliverability/index.html") })
	// New surfaces: the mini-CRM, the support desk, the multi-channel composer, and
	// the channel-settings page. Same CWD-relative serving as the legacy pages above.
	app.Get("/contacts", func(c *fiber.Ctx) error { return c.SendFile("./frontend/contacts/index.html") })
	app.Get("/tickets", func(c *fiber.Ctx) error { return c.SendFile("./frontend/tickets/index.html") })
	app.Get("/messaging", func(c *fiber.Ctx) error { return c.SendFile("./frontend/messaging/index.html") })
	app.Get("/settings", func(c *fiber.Ctx) error { return c.SendFile("./frontend/settings/index.html") })
	// Office-scoped read surfaces for Taxpayer Services: the unified multi-channel
	// senders directory and each caller's recently-contacted history. Both fetch
	// coverage-scoped data client-side; same CWD-relative serving as above.
	app.Get("/senders", func(c *fiber.Ctx) error { return c.SendFile("./frontend/senders/index.html") })
	app.Get("/recently-contacted", func(c *fiber.Ctx) error { return c.SendFile("./frontend/recently-contacted/index.html") })

	// Favicon — served from the globals asset bundle, verbatim from legacy.
	app.Get("/favicon.ico", func(c *fiber.Ctx) error {
		return c.SendFile("./frontend/globals/assets/favicon.ico")
	})
}

// sseTokenAuth authenticates the SSE stream endpoint. EventSource cannot send
// custom headers, so the access token arrives as a ?token= query param (with an
// Authorization-header fallback). In development mode auth is skipped — the
// unguessable per-session job_id is sufficient access control locally.
func sseTokenAuth(jwtSvc *jwt_service.Service, devMode bool) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if devMode {
			return c.Next()
		}

		token := c.Query("token")
		if token == "" {
			if h := c.Get("Authorization"); strings.HasPrefix(h, "Bearer ") {
				token = strings.TrimPrefix(h, "Bearer ")
			}
		}
		if token == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"success": false,
				"message": "Token required. Pass ?token= query parameter.",
			})
		}

		cl, err := jwtSvc.VerifyAccessToken(token)
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"success": false,
				"message": "Invalid or expired token.",
			})
		}

		utils.SetUserContext(c,
			cl.UserID, cl.Name, cl.Email, cl.IRNumber,
			cl.Rank, cl.IsHead, cl.Unit, cl.TaxOffice,
			cl.IsSuperAdmin,
		)
		useclaims.SetScope(c, cl)
		return c.Next()
	}
}

// auditAction wraps a mutating route so that a successful request (no handler
// error, response status < 400) records one best-effort audit entry. It runs the
// downstream handler first, then writes — so the audit reflects the actual
// outcome, not merely the attempt. The writer is fire-and-forget, so a failed
// write never breaks the request. Identity is read from the Fiber Locals the
// auth middleware sets, which keeps this stable across the pending auth fork.
func auditAction(w ports.AuditWriter, action string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		err := c.Next()
		if err == nil && c.Response().StatusCode() < 400 {
			target := c.Params("id")
			if target == "" {
				target = c.Path()
			}
			w.Write(c.UserContext(), ports.AuditEntry{
				ActorID:  utils.GetUserID(c),
				ActorTag: auditActorTag(c),
				Action:   action,
				Target:   target,
				Meta:     c.Method() + " " + c.OriginalURL(),
				IP:       c.IP(),
			})
		}
		return err
	}
}

// auditActorTag resolves the most human-readable label for the acting user,
// preferring name, then email, and falling back to "anonymous" when neither is
// present (e.g. an unauthenticated public route somehow wrapped).
func auditActorTag(c *fiber.Ctx) string {
	if n := utils.GetUserName(c); n != "" {
		return n
	}
	if e := utils.GetUserEmail(c); e != "" {
		return e
	}
	return "anonymous"
}
