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

	"email-service-app/business/identity/logout"
	logouthttp "email-service-app/business/identity/logout/http"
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

	"email-service-app/business/send/dispatch"
	dispatchhttp "email-service-app/business/send/dispatch/http"
	"email-service-app/business/send/listsenders"
	listsendershttp "email-service-app/business/send/listsenders/http"
	sendretry "email-service-app/business/send/retry"
	sendretryhttp "email-service-app/business/send/retry/http"
	"email-service-app/business/send/uploadattachments"
	uploadattachmentshttp "email-service-app/business/send/uploadattachments/http"

	campaignget "email-service-app/business/campaign/get"
	campaigngethttp "email-service-app/business/campaign/get/http"
	campaignlist "email-service-app/business/campaign/list"
	campaignlisthttp "email-service-app/business/campaign/list/http"
	dashmetrics "email-service-app/business/dashboard/metrics"
	dashmetricshttp "email-service-app/business/dashboard/metrics/http"
	deliverabilitydelete "email-service-app/business/deliverability/delete"
	deliverabilitydeletehttp "email-service-app/business/deliverability/delete/http"
	deliverabilitylist "email-service-app/business/deliverability/list"
	deliverabilitylisthttp "email-service-app/business/deliverability/list/http"

	pastcampaignsbytag "email-service-app/business/pastcampaigns/bytag"
	pastcampaignsbytaghttp "email-service-app/business/pastcampaigns/bytag/http"
	pastcampaignsdetail "email-service-app/business/pastcampaigns/detail"
	pastcampaignsdetailhttp "email-service-app/business/pastcampaigns/detail/http"
	pastcampaignslist "email-service-app/business/pastcampaigns/list"
	pastcampaignslisthttp "email-service-app/business/pastcampaigns/list/http"
	pastcampaignsoptions "email-service-app/business/pastcampaigns/options"
	pastcampaignsoptionshttp "email-service-app/business/pastcampaigns/options/http"
	pastcampaignstaggroups "email-service-app/business/pastcampaigns/taggroups"
	pastcampaignstaggroupshttp "email-service-app/business/pastcampaigns/taggroups/http"

	domain "email-service-app/business/_cores/models"
	"email-service-app/business/_cores/ports"
	auditlist "email-service-app/business/audit/list"
	auditlisthttp "email-service-app/business/audit/list/http"
	sendersadd "email-service-app/business/senders/add"
	sendersaddhttp "email-service-app/business/senders/add/http"
	sendersdelete "email-service-app/business/senders/delete"
	sendersdeletehttp "email-service-app/business/senders/delete/http"
	senderslist "email-service-app/business/senders/list"
	senderslisthttp "email-service-app/business/senders/list/http"
	senderssetdefault "email-service-app/business/senders/setdefault"
	senderssetdefaulthttp "email-service-app/business/senders/setdefault/http"
	usersadd "email-service-app/business/users/add"
	usersaddhttp "email-service-app/business/users/add/http"
	userslist "email-service-app/business/users/list"
	userslisthttp "email-service-app/business/users/list/http"
	usersremove "email-service-app/business/users/remove"
	usersremovehttp "email-service-app/business/users/remove/http"
	userssetrole "email-service-app/business/users/setrole"
	userssetrolehttp "email-service-app/business/users/setrole/http"

	// Multi-channel send (SMS/RCS): per-campaign message logs + the dispatch producer.
	sendmessages "email-service-app/business/send/messages"
	sendmessageshttp "email-service-app/business/send/messages/http"
	sendmessage "email-service-app/business/send/sendmessage"
	sendmessagehttp "email-service-app/business/send/sendmessage/http"

	rwrap "email-service-app/infrastructure/cache/redis/wrapper"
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
// probes, the SSO/auth routes, the authenticated profile + dashboard routes, the
// send-campaign pipeline, past campaigns, senders, deliverability, and audit.
func Setup(app *fiber.App, d Deps) {
	// ── Adapters (infrastructure provides the business-owned ports) ───────────
	// Repos take the raw gorm handle, reached through the wrapper's embedded DB.
	userRepo := repositories.NewUserRepo(d.DB.DB)
	smtpCredRepo := repositories.NewSmtpCredentialRepo(d.DB.DB)
	smtpSvc := smtp.New(d.Logger)

	// Send-email adapters. smtpCredRepo doubles as the SenderRepo port; tracking
	// holds the public base URL (for pixel/click URLs) + DB; sse relays worker
	// progress over Redis.
	campaignRepo := repositories.NewCampaignRepo(d.DB.DB)
	emailLogRepo := repositories.NewEmailLogRepo(d.DB.DB)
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

	// senders directory — one adapter, two ports: the credential-create path
	// mirrors each SMTP credential into it (Mirror) and the channel-filtered
	// picker reads it back (List).
	sendersRepo := repositories.NewSendersRepo(d.DB.DB)

	// message-log repo — the SMS/RCS sibling of the email-log repo (read by GET
	// /messages, written by the message consumer).
	messageLogRepo := repositories.NewMessageLogRepo(d.DB.DB)

	// campaign-log repo — the unified Past Campaigns read adapter over BOTH
	// email_logs + message_logs (one UNION-ALL projection, JOIN users for the actor).
	campaignLogRepo := repositories.NewCampaignLogRepo(d.DB.DB)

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

	// The auth middleware reads the raw redis client off the cache wrapper for the
	// blacklist/active/deleted session checks.
	authMw := auth.New(&auth.Config{
		JWTService: jwtSvc,
		Redis:      d.Cache.Client,
	})

	// Superadmin gate, reused by the admin-only sender management + audit oversight
	// routes. Layered AFTER authMw so it reads the is_superadmin local the bearer
	// middleware sets.
	adminOnly := auth.RequireSuperAdmin()

	// Dev-mode flips the SSO flows into the WSO2-skipping bypass.
	devMode := d.Cfg.App.Mode == "development"

	api := app.Group("/api/v1")

	// Health — always public, always ok (liveness: the process is up).
	api.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"success": true, "status": "ok", "service": d.Cfg.App.Name})
	})

	// Readiness — public, but unlike /health it gates on the critical backing
	// services (Postgres + Redis) and returns 503 when one is unreachable, so an
	// orchestrator can hold traffic until the service can actually serve. Mirrors
	// debt-mgt-service's PG-ping readiness probe, extended with the Redis ping the
	// auth/session layer depends on. RabbitMQ + object-store wiring is reported for
	// visibility but does NOT gate readiness (the send pipeline is asynchronous).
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

		// RabbitMQ + object store: presence notes only, NOT gated. The send
		// pipeline publishes asynchronously, so a momentarily unreachable broker
		// shouldn't pull the whole service out of rotation; we surface whether each
		// is wired for visibility. Mirrors debt-mgt-service's rabbitmq presence note.
		if d.Queue != nil && d.Queue.Client != nil {
			checks["rabbitmq"] = "ok"
		} else {
			checks["rabbitmq"] = "down"
		}
		if d.Store != nil && d.Store.Client != nil {
			checks["objectstore"] = "ok"
		} else {
			checks["objectstore"] = "down"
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
	// This is the "skip sign-in" path the FE login page offers for local/demo use.
	if d.Cfg.App.DevLogin {
		authPub.Post("/dev-login", func(c *fiber.Ctx) error {
			ctx := c.UserContext()

			// Optional JSON body. "role" selects which seeded user to sign in as so
			// the login page can try both access levels — {"role":"user"} or
			// {"role":"admin"}. An absent/empty body signs in the earliest-created
			// user (the legacy single "Test user" button's behaviour).
			var body struct {
				Role string `json:"role"`
			}
			_ = c.BodyParser(&body) // tolerate an empty/absent body — role is optional

			var (
				user domain.User
				ferr error
			)
			switch strings.ToLower(strings.TrimSpace(body.Role)) {
			case "user", "officer", "normal":
				user, ferr = userRepo.FindFirstByRole(ctx, false)
			case "admin", "superadmin":
				user, ferr = userRepo.FindFirstByRole(ctx, true)
			default:
				user, ferr = userRepo.FindFirst(ctx)
			}
			if ferr != nil {
				return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
					"success": false,
					"message": "No matching test user. Seed the database (SEED_DATA=true) first.",
				})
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
					"id":            user.ID,
					"name":          user.Name,
					"email":         user.Email,
					"rank":          user.Rank,
					"is_head":       user.IsHead,
					"unit":          user.Unit,
					"tax_office":    user.TaxOffice,
					"is_superadmin": user.IsSuperAdmin,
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

	// ── Nav profile (identity, authenticated) ─────────────────────────────────
	// Reads name/email/admin-flag straight from the JWT claims on the request —
	// the sole source for the nav's user label and for gating the admin-only side
	// panel sections (it carries is_superadmin so the FE need not trust login params).
	api.Get("/nav/profile", authMw, func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"success": true,
			"user": fiber.Map{
				"name":          utils.GetUserName(c),
				"email":         utils.GetUserEmail(c),
				"is_superadmin": utils.GetIsSuperAdmin(c),
			},
		})
	})

	// ── Dashboard summary — authenticated. A single all-time summary endpoint:
	// email outcome counts + SMS send volume + the derived delivery/bounce rates.
	// The sender count the dashboard shows is read from GET /senders (scope-correct),
	// so there is no per-dashboard sender widget.
	dash := api.Group("/dashboard", authMw)
	dash.Get("/metrics", dashmetricshttp.Handler(dashmetrics.UseCase{Emails: emailLogRepo, Messages: messageLogRepo, Campaigns: campaignRepo}))

	// ── Past campaigns — authenticated. The unified per-recipient delivery view
	// across email + SMS/RCS. /logs is the searchable/filterable/
	// sortable list (the default tab); /options feeds its filter dropdowns; the
	// /logs/:channel/:id detail returns one row exactly as sent (subject, body,
	// timestamps, failure reason) for the modal.
	pc := api.Group("/past-campaigns", authMw)
	pc.Get("/logs", pastcampaignslisthttp.Handler(pastcampaignslist.UseCase{Reader: campaignLogRepo}))
	pc.Get("/options", pastcampaignsoptionshttp.Handler(pastcampaignsoptions.UseCase{Reader: campaignLogRepo}))
	pc.Get("/tag-groups", pastcampaignstaggroupshttp.Handler(pastcampaignstaggroups.UseCase{Reader: campaignLogRepo}))
	pc.Get("/by-tag", pastcampaignsbytaghttp.Handler(pastcampaignsbytag.UseCase{Reader: campaignLogRepo}))
	pc.Get("/logs/:channel/:id", pastcampaignsdetailhttp.Handler(pastcampaignsdetail.UseCase{Reader: campaignLogRepo}))
	// POST /retry/:channel/:id re-queues one FAILED row (409 if not failed); the
	// retry use-case lives under send/ because it republishes the send-owned queue
	// jobs and reuses the dispatch ports (credential, attachments, tracker).
	pc.Post("/retry/:channel/:id", auditAction(auditWriter, "campaign.retry"), sendretryhttp.Handler(sendretry.UseCase{
		EmailLogs:   emailLogRepo,
		Messages:    messageLogRepo,
		Campaigns:   campaignRepo,
		Senders:     smtpCredRepo,
		Directory:   sendersRepo,
		Attachments: attachmentRepo,
		Tracker:     trackingSvc,
		Queue:       d.Queue,
		MsgQueue:    d.Queue,
	}))

	// ── Email deliverability — admin only (README §4). The suppression ledger behind the
	// admin page, globally keyed by address:
	//   GET    /          → one page of failed-address rows (newest failure first),
	//                       searchable by email OR recipient id; suppress_threshold rides
	//                       the envelope so the FE can badge which rows are dead;
	//   DELETE /:id       → remove one address (:id = the email key) so the send path stops
	//                       skipping it — the worker re-creates the row on the next failure.
	dlv := api.Group("/deliverability", authMw, adminOnly)
	dlv.Get("/", deliverabilitylisthttp.Handler(deliverabilitylist.UseCase{Ledger: deliverabilityRepo}))
	dlv.Delete("/:id", auditAction(auditWriter, "deliverability.delete"), deliverabilitydeletehttp.Handler(deliverabilitydelete.UseCase{Ledger: deliverabilityRepo}))

	// ── Senders directory + management — authenticated. GET / is the unified
	// sender picker across every channel (?channel=&provider= select
	// the smtp / mailgun / sms / rcs view), readable by any signed-in user because
	// the Send Campaign wizard resolves its default sender through it. Every MUTATING
	// route below is superadmin-only (adminOnly):
	//   POST /test-and-add → add an Email·SMTP sender (probes the server first, then
	//                        mirrors into the directory);
	//   POST /             → register a non-SMTP sender, saved INACTIVE until tested;
	//   PUT  /:id/default  → make a sender the single default for its channel (+ reply-to);
	//   GET/PUT /:id       → load + update one SMTP credential (:id = CREDENTIAL id);
	//   DELETE /:id        → remove a sender + any linked credential (:id = SENDER id).
	// The :id space differs by route: the SMTP credential edit pair carries credential
	// ids, while PUT /:id/default and DELETE /:id carry senders-directory ids. Distinct
	// from the legacy /send-email/senders (raw SMTP-credential list for that picker).
	snd := api.Group("/senders", authMw)
	snd.Get("/", senderslisthttp.Handler(senderslist.UseCase{Repo: sendersRepo}))
	snd.Post("/test-and-add", adminOnly, auditAction(auditWriter, "sender.add"), testandaddhttp.Handler(testandadd.UseCase{Repo: smtpCredRepo, Tester: smtpSvc, Directory: sendersRepo}))
	snd.Post("/", adminOnly, auditAction(auditWriter, "sender.add"), sendersaddhttp.Handler(sendersadd.UseCase{Manager: sendersRepo}))
	snd.Put("/:id/default", adminOnly, auditAction(auditWriter, "sender.set_default"), senderssetdefaulthttp.Handler(senderssetdefault.UseCase{Manager: sendersRepo}))
	snd.Get("/:id", adminOnly, smtpgethttp.Handler(smtpget.UseCase{Repo: smtpCredRepo}))
	snd.Put("/:id", adminOnly, auditAction(auditWriter, "sender.update"), smtpupdatehttp.Handler(smtpupdate.UseCase{Repo: smtpCredRepo, Tester: smtpSvc}))
	snd.Delete("/:id", adminOnly, auditAction(auditWriter, "sender.delete"), sendersdeletehttp.Handler(sendersdelete.UseCase{Manager: sendersRepo}))

	// ── Campaigns — authenticated. A paginated list + a single fetch.
	camp := api.Group("/campaigns", authMw)
	camp.Get("/", campaignlisthttp.Handler(campaignlist.UseCase{Repo: campaignRepo}))
	camp.Get("/:id", campaigngethttp.Handler(campaignget.UseCase{Repo: campaignRepo}))

	// ── Send-email — authenticated. The dispatch use-case is the producer half of
	// the send pipeline; the worker runtime is the consumer.
	// authMw is applied PER-ROUTE here, NOT at the group level. The SSE progress
	// stream (/api/v1/send-email/stream/:job_id) is registered on the bare app with
	// its own ?token= sseTokenAuth, but it lives under this same /send-email prefix —
	// and Fiber group/Use middleware matches by prefix, so a group-level authMw would
	// ALSO guard the stream and 401 EventSource (which cannot send an Authorization
	// header). Keeping authMw per-route lets the stream bypass the bearer check.
	se := api.Group("/send-email")
	se.Get("/senders", authMw, listsendershttp.Handler(listsenders.UseCase{Senders: smtpCredRepo}))
	se.Post("/upload-attachments", authMw, uploadattachmentshttp.Handler(
		uploadattachments.UseCase{Store: d.Store, Attachments: attachmentRepo},
		d.Cfg.Attachment.MaxSizeBytes, d.Cfg.Attachment.MaxCount,
	))
	se.Post("/dispatch", authMw, auditAction(auditWriter, "send.dispatch"), dispatchhttp.Handler(dispatch.UseCase{
		Senders:     smtpCredRepo,
		Directory:   sendersRepo,
		Campaigns:   campaignRepo,
		Attachments: attachmentRepo,
		EmailLogs:   emailLogRepo,
		Queue:       d.Queue,
		Tracker:     trackingSvc,
	}))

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

	// ── Audit trail — superadmin-only oversight view of every recorded action.
	// The mutating routes above feed this through auditAction; here it is read
	// back, newest-first, filterable by action prefix + actor.
	api.Get("/audit", authMw, adminOnly,
		auditlisthttp.Handler(auditlist.UseCase{Repo: auditRepo}))

	// ── User management — superadmin-only (the whole group is gated). The roster
	// doubles as the SSO allow-list: only a registered email may sign in, so adding a
	// user here is what grants access. PUT /:id/role promotes/demotes (is_superadmin),
	// DELETE /:id is a soft remove (row kept for audit). All four feed the audit trail.
	usr := api.Group("/users", authMw, adminOnly)
	usr.Get("/", userslisthttp.Handler(userslist.UseCase{Manager: userRepo}))
	usr.Post("/", auditAction(auditWriter, "user.add"), usersaddhttp.Handler(usersadd.UseCase{Manager: userRepo}))
	usr.Put("/:id/role", auditAction(auditWriter, "user.set_role"), userssetrolehttp.Handler(userssetrole.UseCase{Manager: userRepo}))
	usr.Delete("/:id", auditAction(auditWriter, "user.remove"), usersremovehttp.Handler(usersremove.UseCase{Manager: userRepo}))

	// ── SSE stream — registered on the bare app (NOT the bearer-auth group):
	// EventSource can't send an Authorization header, so the token rides as a
	// ?token= query param, verified by sseTokenAuth (dev mode skips it).
	app.Get("/api/v1/send-email/stream/:job_id", sseTokenAuth(jwtSvc, devMode), sse.StreamHandler(sseSvc))

	// ── Tracking — public open pixel + click redirect, called by recipients'
	// mail clients, so no auth.
	app.Get("/track-email/open", tracking.OpenHandler(trackingSvc))
	app.Get("/track-email/click", tracking.ClickHandler(trackingSvc))

	// ── Page routes ───────────────────────────────────────────────────────────
	// Open pages serve their shell to anyone and let the page JS handle 401 →
	// redirect to /login (the shells hold no secrets; data is Bearer-gated). Admin
	// pages, however, are gated HERE with adminPage so a non-admin can't open them
	// by typing the URL — the nav link is hidden client-side, but that only stops
	// discovery, not direct navigation. adminPage reads the access token from the
	// cookie the frontend mirrors (a navigation carries no Authorization header) and
	// redirects: signed-out → /login, signed-in-non-admin → /.
	// The binary runs with CWD=/app and the frontend/ tree is copied alongside it,
	// so the same relative "./frontend/..." paths resolve. Paired with the
	// app.Static("/static", "./frontend") mount in main.go, this keeps the backend
	// serving the UI.
	adminPage := auth.RequireSuperAdminPage(jwtSvc)
	app.Get("/login", func(c *fiber.Ctx) error { return c.SendFile("./frontend/login/index.html") })
	app.Get("/", func(c *fiber.Ctx) error { return c.SendFile("./frontend/dashboard/index.html") })
	app.Get("/send-email", func(c *fiber.Ctx) error { return c.SendFile("./frontend/send-email/index.html") })
	app.Get("/past-campaigns", func(c *fiber.Ctx) error { return c.SendFile("./frontend/past-campaigns/index.html") })
	app.Get("/email-deliverability", adminPage, func(c *fiber.Ctx) error { return c.SendFile("./frontend/email-deliverability/index.html") })
	app.Get("/senders", adminPage, func(c *fiber.Ctx) error { return c.SendFile("./frontend/senders/index.html") })
	app.Get("/users", adminPage, func(c *fiber.Ctx) error { return c.SendFile("./frontend/users/index.html") })
	app.Get("/audit", adminPage, func(c *fiber.Ctx) error { return c.SendFile("./frontend/audit/index.html") })

	// Favicon — served from the globals asset bundle.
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
				ActorIR:  utils.GetUserIRNo(c),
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
