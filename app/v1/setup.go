// app/v1/setup.go
package v1

import (
	"fmt"
	"runtime/debug"
	"strings"

	auth_ctrl "email-service-app/internal/controllers/auth"
	campaign_ctrl "email-service-app/internal/controllers/campaign"
	email_ctrl "email-service-app/internal/controllers/email"
	smtp_cred_ctrl "email-service-app/internal/controllers/smtp_cred"
	sse_ctrl "email-service-app/internal/controllers/sse"
	stats_ctrl "email-service-app/internal/controllers/stats"
	template_ctrl "email-service-app/internal/controllers/template"
	tracking_ctrl "email-service-app/internal/controllers/tracking"

	tracking_service "email-service-app/internal/services/tracking"

	attachment_repo "email-service-app/internal/repositories/attachment"
	campaign_repo "email-service-app/internal/repositories/campaign"
	email_log_repo "email-service-app/internal/repositories/email_log"
	recipient_repo "email-service-app/internal/repositories/recipient"
	smtp_cred_repo "email-service-app/internal/repositories/smtp_cred"
	template_repo "email-service-app/internal/repositories/template"
	user_repo "email-service-app/internal/repositories/user"

	auth_service "email-service-app/internal/services/auth"
	campaign_service "email-service-app/internal/services/campaign"
	email_service "email-service-app/internal/services/email"
	jwt_service "email-service-app/internal/services/jwt"
	smtp_service "email-service-app/internal/services/smtp"
	smtp_cred_service "email-service-app/internal/services/smtp_cred"
	sse_service "email-service-app/internal/services/sse"
	stats_service "email-service-app/internal/services/stats"
	template_service "email-service-app/internal/services/template"

	sso "email-service-app/external/sso"
	"email-service-app/models"
	"email-service-app/pkg/config"
	auth_mw "email-service-app/pkg/middleware/auth"
	cors_mw "email-service-app/pkg/middleware/cors"
	ratelimit "email-service-app/pkg/middleware/ratelimit"
	"email-service-app/pkg/storage/minio"
	"email-service-app/pkg/storage/rabbitmq"
	"email-service-app/pkg/storage/redis"
	"email-service-app/pkg/utils"

	"github.com/go-playground/validator/v10"
	"github.com/goccy/go-json"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// Setup wires all dependencies and registers all routes.
func Setup(
	logger *zap.Logger,
	_ *validator.Validate,
	db *gorm.DB,
	redisClient *redis.Client,
	rabbitClient *rabbitmq.Client,
	minioClient *minio.Client,
) *fiber.App {

	cfg := config.GetConfig()

	// ── Fiber ─────────────────────────────────────────────────────────────────
	app := fiber.New(fiber.Config{
		AppName:               "NRS Email Service v3",
		JSONEncoder:           json.Marshal,
		JSONDecoder:           json.Unmarshal,
		DisableStartupMessage: true,
		BodyLimit:             10 << 20, // 10 MB — per-file validated in the dispatch handler
		ErrorHandler:          utils.GlobalErrorHandler,
	})

	// ── Recovery ──────────────────────────────────────────────────────────────
	app.Use(recover.New(recover.Config{
		EnableStackTrace: true,
		StackTraceHandler: func(c *fiber.Ctx, e interface{}) {
			logger.Error("panic recovered",
				zap.String("panic", fmt.Sprintf("%v", e)),
				zap.String("stack", string(debug.Stack())),
			)
			_ = c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"success": false,
				"message": "Internal server error",
			})
		},
	}))

	// ── Global middleware ──────────────────────────────────────────────────────
	app.Use(cors_mw.New())
	app.Use(securityHeaders())
	app.Use(requestLogger(logger))

	// ── Static files ──────────────────────────────────────────────────────────
	app.Static("/static", "./FRONTEND")

	// ── Page routes (no server-side auth — JS handles 401 → redirect to /login) ──
	app.Get("/login", func(c *fiber.Ctx) error { return c.SendFile("./FRONTEND/login/index.html") })
	app.Get("/", func(c *fiber.Ctx) error { return c.SendFile("./FRONTEND/dashboard/index.html") })
	app.Get("/home", func(c *fiber.Ctx) error { return c.SendFile("./FRONTEND/home/index.html") })
	app.Get("/contact", func(c *fiber.Ctx) error { return c.SendFile("./FRONTEND/contact/index.html") })
	app.Get("/email-addresses", func(c *fiber.Ctx) error { return c.SendFile("./FRONTEND/email-addresses/index.html") })
	app.Get("/saved-templates", func(c *fiber.Ctx) error { return c.SendFile("./FRONTEND/saved-templates/index.html") })
	app.Get("/send-email", func(c *fiber.Ctx) error { return c.SendFile("./FRONTEND/send-email/index.html") })
	app.Get("/profile", func(c *fiber.Ctx) error { return c.SendFile("./FRONTEND/profile/index.html") })
	app.Get("/past-emails", func(c *fiber.Ctx) error { return c.SendFile("./FRONTEND/past-emails/index.html") })

	// ── Build services ─────────────────────────────────────────────────────────

	jwtSvc := jwt_service.NewService(cfg.JWT.AccessSecret, cfg.JWT.RefreshSecret, cfg.JWT.AccessExpiry, cfg.JWT.RefreshExpiry)
	ssoClient, _ := sso.NewClient(&sso.Config{
		IssuerURL:    cfg.SSO.IssuerURL,
		AuthURL:      cfg.SSO.AuthURL,
		TokenURL:     cfg.SSO.TokenURL,
		UserInfoURL:  cfg.SSO.UserInfoURL,
		LogoutURL:    cfg.SSO.LogoutURL,
		ClientID:     cfg.SSO.ClientID,
		ClientSecret: cfg.SSO.ClientSecret,
		CallbackURL:  cfg.SSO.CallbackURL,
		Scopes:       cfg.SSO.Scopes,
	}, logger)

	// Repositories
	userRepo := user_repo.New(db)
	templateRepo := template_repo.New(db)
	campaignRepo := campaign_repo.New(db)
	emailLogRepo := email_log_repo.New(db)
	smtpCredRepo := smtp_cred_repo.New(db)
	attachmentRepo := attachment_repo.New(db)
	recipientRepo := recipient_repo.New(db)
	_ = userRepo // instantiated for profile update/invite/delete (currently inline handlers)

	// Services
	authSvc := auth_service.NewService(db, redisClient, jwtSvc, logger)
	templateSvc := template_service.New(logger, templateRepo, redisClient)
	campaignSvc := campaign_service.New(logger, campaignRepo, emailLogRepo)
	trackingSvc := tracking_service.New(db, logger)
	smtpSvc := smtp_service.New(logger)
	smtpCredSvc := smtp_cred_service.New(smtpCredRepo, smtpSvc, logger)
	emailSvc := email_service.New(logger, cfg, db, redisClient, rabbitClient, minioClient,
		smtpCredRepo, emailLogRepo, campaignRepo, templateRepo, attachmentRepo, recipientRepo, trackingSvc)
	statsSvc := stats_service.New(logger, campaignRepo, emailLogRepo, smtpCredRepo)
	sseSvc := sse_service.New(logger, redisClient)

	// Auth middleware (shared between protected route groups)
	authMiddleware := auth_mw.New(&auth_mw.Config{
		JWTService:  jwtSvc,
		RedisClient: redisClient,
	})

	// Controllers
	authCtrl := auth_ctrl.NewController(authSvc, ssoClient, redisClient, logger)
	templateCtrl := template_ctrl.New(logger, templateSvc)
	campaignCtrl := campaign_ctrl.New(logger, campaignSvc)
	emailCtrl := email_ctrl.New(logger, emailSvc)
	statsCtrl := stats_ctrl.New(logger, statsSvc)
	sseCtrl := sse_ctrl.New(logger, sseSvc)
	trackingCtrl := tracking_ctrl.New(logger, trackingSvc)
	smtpCredCtrl := smtp_cred_ctrl.New(logger, smtpCredSvc)

	// ── Routes ────────────────────────────────────────────────────────────────

	// Health — always public
	app.Get("/api/v1/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"success": true, "status": "ok"})
	})

	app.Get("/favicon.ico", func(c *fiber.Ctx) error {
		return c.SendFile("./FRONTEND/globals/assets/favicon.ico")
	})

	// Tracking routes — public, no auth (called by email clients)
	registerTrackingRoutes(app, trackingCtrl)

	// Auth routes — public (loginAPILimiter) and protected
	registerAuthRoutes(app, authCtrl, authMiddleware, redisClient, jwtSvc)

	// SSE stream — must be outside auth middleware because EventSource cannot
	// send Authorization headers. Token is passed as ?token= query param instead.
	app.Get("/api/v1/send-email/stream/:job_id", sseTokenAuth(jwtSvc, redisClient), sseCtrl.Stream)

	// All other API routes — authenticated + 5000/hr per user
	api := app.Group("/api/v1",
		ratelimit.APILimiter(redisClient),
		authMiddleware,
	)

	registerProfileRoutes(api, db, redisClient)
	registerSmtpCredRoutes(api, smtpCredCtrl)
	registerTemplateRoutes(api, templateCtrl)
	registerEmailRoutes(api, emailCtrl, redisClient)
	registerCampaignRoutes(api, campaignCtrl)
	registerStatsRoutes(api, statsCtrl)
	registerNavRoutes(api)

	logger.Info("NRS Email Service v3 ready", zap.String("port", cfg.Server.Port))
	return app
}

// ── Route registration helpers ────────────────────────────────────────────────

func registerAuthRoutes(
	app *fiber.App,
	authCtrl *auth_ctrl.Controller,
	authMW fiber.Handler,
	r *redis.Client,
	jwtSvc *jwt_service.Service,
) {
	// Public — loginAPILimiter (150/hr per IP)
	pub := app.Group("/api/v1/auth", ratelimit.AuthLimiter(r))
	pub.Get("/sso/initiate", authCtrl.Initiate)
	pub.Get("/sso/callback", authCtrl.Callback)
	pub.Post("/token/refresh", authCtrl.RefreshToken)

	// Protected — requires valid access token
	priv := app.Group("/api/v1/auth",
		ratelimit.APILimiter(r),
		auth_mw.New(&auth_mw.Config{JWTService: jwtSvc, RedisClient: r}),
	)
	priv.Post("/logout", authCtrl.Logout)
	priv.Get("/is-superadmin", authCtrl.IsSuperAdmin)
	_ = authMW
}

// Profile routes — GET reads from JWT claims; PUT/POST/DELETE write to DB.
func registerProfileRoutes(api fiber.Router, db *gorm.DB, redisClient *redis.Client) {
	userRepo := user_repo.New(db)

	api.Get("/profile", func(c *fiber.Ctx) error {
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

	// Contact
	api.Post("/contact", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"success": true, "message": "Message received"})
	})

	// Nav profile — name + email only
	api.Get("/nav/profile", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"success": true,
			"user": fiber.Map{
				"name":  utils.GetUserName(c),
				"email": utils.GetUserEmail(c),
			},
		})
	})

	// Profile update — rank, unit, tax_office, is_head are editable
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
		userID := utils.GetUserID(c)
		if err := userRepo.UpdateProfile(c.Context(), userID, b.Rank, b.Unit, b.TaxOffice, b.IsHead); err != nil {
			return c.Status(500).JSON(fiber.Map{"success": false, "message": "Failed to update profile"})
		}
		return c.JSON(fiber.Map{
			"success": true,
			"message": "Profile updated successfully",
			"data": fiber.Map{
				"id":            userID,
				"name":          utils.GetUserName(c),
				"email":         utils.GetUserEmail(c),
				"rank":          b.Rank,
				"is_head":       b.IsHead,
				"unit":          b.Unit,
				"tax_office":    b.TaxOffice,
				"is_superadmin": utils.GetIsSuperAdmin(c),
				"ir_no":         utils.GetUserIRNo(c),
			},
		})
	})

	// User invite — creates a new user or reactivates a deleted one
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
		if strings.TrimSpace(b.Name) == "" {
			return c.Status(400).JSON(fiber.Map{"success": false, "message": "Name is required"})
		}
		if strings.TrimSpace(b.Email) == "" {
			return c.Status(400).JSON(fiber.Map{"success": false, "message": "Email address is required"})
		}
		if strings.TrimSpace(b.TaxOffice) == "" {
			return c.Status(400).JSON(fiber.Map{"success": false, "message": "Tax office is required"})
		}

		email := strings.ToLower(strings.TrimSpace(b.Email))

		// Check if user exists (including deleted)
		existing, _ := userRepo.FindByEmailIncludingDeleted(c.Context(), email)
		if existing != nil {
			if !existing.DeletedAccount {
				return c.Status(409).JSON(fiber.Map{
					"success": false,
					"message": "A user with this email already exists",
				})
			}
			// Reactivate deleted user
			if err := userRepo.Reactivate(c.Context(), existing.ID); err != nil {
				return c.Status(500).JSON(fiber.Map{"success": false, "message": "Failed to reactivate user"})
			}
			// Clear the deleted flag from Redis
			_ = redisClient.Del(fmt.Sprintf("user:deleted:%s", existing.ID))

			return c.Status(201).JSON(fiber.Map{
				"success": true,
				"message": fmt.Sprintf("Account for %s has been reactivated. They can sign in via SSO.", email),
			})
		}

		// New user — only super admins can grant super admin
		grantSuperAdmin := b.IsSuperAdmin && utils.GetIsSuperAdmin(c)
		if b.IsHead == "" {
			b.IsHead = "NO"
		}

		newUser := &models.User{
			Name:         strings.ToUpper(strings.TrimSpace(b.Name)),
			Email:        email,
			Rank:         b.Rank,
			IsHead:       strings.ToUpper(b.IsHead),
			Unit:         b.Unit,
			TaxOffice:    b.TaxOffice,
			IsSuperAdmin: grantSuperAdmin,
			CreatedBy:    utils.GetUserID(c),
		}
		if err := userRepo.Create(c.Context(), newUser); err != nil {
			if strings.Contains(err.Error(), "unique") || strings.Contains(err.Error(), "duplicate") {
				return c.Status(409).JSON(fiber.Map{"success": false, "message": "A user with this email already exists"})
			}
			return c.Status(500).JSON(fiber.Map{"success": false, "message": "Failed to create user"})
		}

		return c.Status(201).JSON(fiber.Map{
			"success": true,
			"message": fmt.Sprintf("Invitation sent to %s. They will receive SSO login instructions.", email),
			"data":    newUser,
		})
	})

	// Account deletion — saves confirmation to DB, flags user as deleted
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
		const prefix = "YES, DELETE MY ACCOUNT. IR NO. IS "
		if !strings.HasPrefix(b.Confirmation, prefix) || len(b.Confirmation) <= len(prefix) {
			return c.Status(400).JSON(fiber.Map{
				"success": false,
				"message": `Statement must begin with "YES, DELETE MY ACCOUNT. IR NO. IS " followed by your IR number.`,
			})
		}

		userID := utils.GetUserID(c)

		// Soft-delete in DB — stores the typed confirmation string for audit
		if err := userRepo.SoftDelete(c.Context(), userID, b.Confirmation); err != nil {
			return c.Status(500).JSON(fiber.Map{"success": false, "message": "Failed to delete account"})
		}

		// Set Redis flag — auth middleware checks this to block further requests.
		// No TTL — stays until a re-invite calls Reactivate + clears this key.
		_ = redisClient.Set(fmt.Sprintf("user:deleted:%s", userID), "true")

		// Blacklist current access token so this session ends immediately
		token := strings.TrimPrefix(c.Get("Authorization"), "Bearer ")
		if token != "" {
			_ = redisClient.SetEx(
				fmt.Sprintf("token:blacklist:%s", token),
				"deleted",
				24*60*60, // 24 hours — token will expire on its own before this
			)
		}

		return c.JSON(fiber.Map{
			"success": true,
			"message": "Account deletion recorded. You will be logged out.",
			"logged":  true,
		})
	})
}

// registerSmtpCredRoutes wires email address CRUD (smtp_credentials).
// The /send-email/senders route is separate because it serves the send-email page.
// The /dashboard/email-addresses route in registerStatsRoutes serves the DASHBOARD WIDGET (top senders summary).
// This group serves the email-addresses MANAGEMENT PAGE with full CRUD.
func registerSmtpCredRoutes(api fiber.Router, ctrl *smtp_cred_ctrl.Controller) {
	ea := api.Group("/dashboard/email-addresses")
	ea.Post("/test-and-add", ctrl.TestAndAdd)
	ea.Get("/:id", ctrl.GetByID)
	ea.Put("/:id", ctrl.Update)
	// NOTE: The listing endpoint at GET /dashboard/email-addresses (no sub-path)
	// is handled by statsCtrl.EmailAddresses in registerStatsRoutes — it returns
	// top senders for the dashboard widget. The full CRUD list for the email-addresses
	// management page uses GET /dashboard/email-addresses?limit=50 which hits the
	// same statsCtrl endpoint (frontend uses limit=50 for the full page, limit=5 for
	// the dashboard card).
}

func registerTemplateRoutes(api fiber.Router, ctrl *template_ctrl.Controller) {
	t := api.Group("/templates")
	t.Get("/meta/query-details", ctrl.QueryDetails) // before /:id
	t.Post("/preview", ctrl.Preview)
	t.Get("/", ctrl.List)
	t.Get("/:id", ctrl.Get)
	t.Post("/", ctrl.Create)
	t.Put("/:id", ctrl.Update)
	t.Delete("/:id", ctrl.Delete)
}

func registerEmailRoutes(api fiber.Router, ctrl *email_ctrl.Controller, r *redis.Client) {
	e := api.Group("/send-email")
	e.Get("/senders", ctrl.ListSenders)
	e.Get("/search-recipients", ctrl.SearchRecipients)
	e.Post("/validate-recipients", ctrl.ValidateRecipients)
	e.Post("/upload-attachments", ctrl.UploadAttachments)
	e.Post("/dispatch", ratelimit.DispatchLimiter(r), ctrl.Dispatch)
	// SSE stream is registered on app (public) in Setup() — EventSource can't send headers
}

func registerCampaignRoutes(api fiber.Router, ctrl *campaign_ctrl.Controller) {
	c := api.Group("/campaigns")
	c.Get("/", ctrl.List)
	c.Get("/:id", ctrl.Get)
}

func registerStatsRoutes(api fiber.Router, ctrl *stats_ctrl.Controller) {
	d := api.Group("/dashboard")
	d.Get("/metrics", ctrl.Metrics)
	d.Get("/email-addresses", ctrl.EmailAddresses)
	d.Get("/user-profile", ctrl.UserProfile)
	d.Get("/event-logs", ctrl.EventLogs)

	pe := api.Group("/past-emails")
	pe.Get("/logs", ctrl.PastEmailLogs)
	pe.Get("/summary", ctrl.PastEmailSummary)
	pe.Get("/grouped", ctrl.PastEmailGrouped)
}

func registerNavRoutes(_ fiber.Router) {
	// nav/profile and contact already registered in registerProfileRoutes
}

// registerTrackingRoutes registers public open/click tracking endpoints.
// These are called by email clients (open pixel) and recipients clicking links,
// so they must NOT require authentication.
func registerTrackingRoutes(app *fiber.App, ctrl *tracking_ctrl.Controller) {
	app.Get("/track-email/open", ctrl.Open)
	app.Get("/track-email/click", ctrl.Click)
}

// ── Shared middleware ─────────────────────────────────────────────────────────

func securityHeaders() fiber.Handler {
	return func(c *fiber.Ctx) error {
		c.Set("X-XSS-Protection", "1; mode=block")
		c.Set("X-Frame-Options", "SAMEORIGIN")
		c.Set("X-Content-Type-Options", "nosniff")
		c.Set("Referrer-Policy", "no-referrer")
		if c.Secure() {
			c.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}
		return c.Next()
	}
}

func requestLogger(logger *zap.Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		err := c.Next()
		status := c.Response().StatusCode()
		level := zap.InfoLevel
		if status >= 500 {
			level = zap.ErrorLevel
		} else if status >= 400 {
			level = zap.WarnLevel
		}
		logger.Log(level, "request",
			zap.String("method", c.Method()),
			zap.String("path", c.Path()),
			zap.Int("status", status),
			zap.String("ip", c.IP()),
		)
		return err
	}
}

var _ = strings.TrimSpace // keep import

// sseTokenAuth is a lightweight auth middleware for the SSE stream endpoint.
// EventSource (browser API) cannot send custom headers, so the token is
// passed as a query parameter: /stream/:job_id?token=<access_token>
//
// In development mode, auth is skipped — the job_id itself is unpredictable
// and per-session, which is sufficient for local testing.
func sseTokenAuth(jwtSvc *jwt_service.Service, redisClient *redis.Client) fiber.Handler {
	cfg := config.GetConfig()
	return func(c *fiber.Ctx) error {
		// Dev mode: skip auth — job_id is sufficient access control locally
		if cfg.App.Mode == "development" {
			return c.Next()
		}

		_ = redisClient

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

		claims, err := jwtSvc.VerifyAccessToken(token)
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"success": false,
				"message": "Invalid or expired token.",
			})
		}

		utils.SetUserContext(c,
			claims.UserID, claims.Name, claims.Email, claims.IRNumber,
			claims.Rank, claims.IsHead, claims.Unit, claims.TaxOffice,
			claims.IsSuperAdmin,
		)
		return c.Next()
	}
}
