// internal/controllers/auth/auth.go
package auth_controller

import (
	"fmt"
	"net/url"
	"strings"
	"time"

	sso "email-service-app/external/sso"
	auth_service "email-service-app/internal/services/auth"
	"email-service-app/models"
	"email-service-app/pkg/config"
	"email-service-app/pkg/storage/redis"
	"email-service-app/pkg/utils"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

// Controller handles all SSO auth routes.
//
// Token flow (mirrors mock + Node.js sso-config.js):
//
//	GET  /api/v1/auth/sso/initiate  → generate PKCE + state → redirect to WSO2
//	GET  /api/v1/auth/sso/callback  → validate state, exchange code, issue tokens
//	                                  → redirect to /login?token=...&name=...&...
//	POST /api/v1/auth/token/refresh → rotate tokens → JSON { access_token, refresh_token, ... }
//	POST /api/v1/auth/logout        → blacklist + delete Redis keys
//	GET  /api/v1/auth/is-superadmin → { is_superadmin: bool }
//
// Tokens are returned in the JSON body / redirect query params.
// Never in cookies — frontend (AuthManager.js) stores them in localStorage.
type Controller struct {
	authSvc *auth_service.Service
	sso     *sso.Client
	redis   *redis.Client
	cfg     *config.Configuration
	logger  *zap.Logger
}

func NewController(
	authSvc *auth_service.Service,
	ssoClient *sso.Client,
	redis *redis.Client,
	logger *zap.Logger,
) *Controller {
	return &Controller{
		authSvc: authSvc,
		sso:     ssoClient,
		redis:   redis,
		cfg:     config.GetConfig(),
		logger:  logger,
	}
}

// ─── SSO Initiate ─────────────────────────────────────────────────────────────

// Initiate generates a PKCE pair and state, stores the verifier in Redis with a
// 5-minute TTL, then redirects the browser to the WSO2 authorisation URL.
//
// In development mode (APP_MODE=development), WSO2 is skipped entirely.
// A dummy state is stored in Redis and the browser is redirected straight
// to our own callback endpoint, which then looks up the first user in the DB.
func (ctrl *Controller) Initiate(c *fiber.Ctx) error {
	// ── Dev-mode bypass — no WSO2 needed ──────────────────────────────────
	if ctrl.cfg.App.Mode == "development" {
		state := fmt.Sprintf("dev_state_%d", time.Now().UnixNano())
		_ = ctrl.redis.SetEx("sso:state:"+state, "dev_verifier", 5*time.Minute)
		ctrl.logger.Info("dev-mode sso: bypassing WSO2", zap.String("state", state))
		return c.Redirect(fmt.Sprintf(
			"/api/v1/auth/sso/callback?code=dev_code_%d&state=%s",
			time.Now().UnixMilli(), state,
		), fiber.StatusFound)
	}

	pkce, err := ctrl.sso.GeneratePKCE()
	if err != nil {
		ctrl.logger.Error("pkce generation failed", zap.Error(err))
		return c.Redirect(ctrl.loginError("sso_init_failed"), fiber.StatusFound)
	}

	state := ctrl.sso.GenerateState()

	// Store state → verifier in Redis — one-time use, 5-minute TTL
	if err := ctrl.redis.SetEx("sso:state:"+state, pkce.CodeVerifier, 5*time.Minute); err != nil {
		ctrl.logger.Error("failed to store sso state in redis", zap.Error(err))
		return c.Redirect(ctrl.loginError("sso_init_failed"), fiber.StatusFound)
	}

	authURL := ctrl.sso.BuildAuthURL(state, pkce.CodeChallenge)
	ctrl.logger.Info("sso initiate", zap.String("state", state))
	return c.Redirect(authURL, fiber.StatusFound)
}

// ─── SSO Callback ─────────────────────────────────────────────────────────────

// Callback handles the WSO2 redirect after the user authenticates.
//
// Steps:
//  1. Validate that the state matches what was stored in Redis (one-time use)
//  2. Exchange the auth code for WSO2 tokens (PKCE code_verifier from Redis)
//  3. Fetch user info from WSO2 userinfo endpoint
//  4. Look up the user in our DB (must be pre-invited — no auto-creation)
//  5. Issue our own JWT pair and store both tokens in Redis
//  6. Redirect to /login?token=...&refresh=...&name=...&...
//     (frontend LoginModel.handleCallbackParams reads these, stores in localStorage)
func (ctrl *Controller) Callback(c *fiber.Ctx) error {
	// WSO2 error
	if wso2Err := c.Query("error"); wso2Err != "" {
		desc := c.Query("error_description", "SSO error")
		ctrl.logger.Warn("wso2 error in callback",
			zap.String("error", wso2Err),
			zap.String("desc", desc),
		)
		return c.Redirect(ctrl.loginError(wso2Err), fiber.StatusFound)
	}

	code := c.Query("code")
	state := c.Query("state")
	if code == "" {
		return c.Redirect(ctrl.loginError("missing_code"), fiber.StatusFound)
	}
	if state == "" {
		return c.Redirect(ctrl.loginError("missing_state"), fiber.StatusFound)
	}

	// Retrieve and immediately delete verifier (one-time use)
	stateKey := "sso:state:" + state
	verifier, err := ctrl.redis.Get(stateKey)
	if err != nil || verifier == "" {
		ctrl.logger.Warn("sso state not found or expired", zap.String("state", state))
		return c.Redirect(ctrl.loginError("invalid_state"), fiber.StatusFound)
	}
	ctrl.redis.Del(stateKey) //nolint:errcheck

	// ── Dev-mode bypass — skip WSO2, use first seeded user from DB ────────
	if ctrl.cfg.App.Mode == "development" && strings.HasPrefix(code, "dev_code_") {
		return ctrl.devModeCallback(c)
	}

	// Exchange code for WSO2 tokens
	tokenResp, err := ctrl.sso.ExchangeCode(c.Context(), code, verifier)
	if err != nil {
		ctrl.logger.Error("code exchange failed", zap.Error(err))
		return c.Redirect(ctrl.loginError("code_exchange_failed"), fiber.StatusFound)
	}

	// Fetch user identity from WSO2
	userInfo, err := ctrl.sso.GetUserInfo(c.Context(), tokenResp.AccessToken)
	if err != nil || userInfo.Email == "" {
		ctrl.logger.Error("userinfo fetch failed", zap.Error(err))
		return c.Redirect(ctrl.loginError("userinfo_failed"), fiber.StatusFound)
	}

	// Find user in our DB — must be pre-invited, no auto-creation
	user, err := ctrl.authSvc.FindUserByEmail(c.Context(), userInfo.Email)
	if err != nil {
		ctrl.logger.Warn("user not found after sso callback",
			zap.String("email", userInfo.Email),
			zap.Error(err),
		)
		return c.Redirect(ctrl.loginError("user_not_found"), fiber.StatusFound)
	}

	// Issue our own JWT pair (stored in Redis by IssueTokens)
	accessToken, refreshToken, expiresAt, err := ctrl.authSvc.IssueTokens(user)
	if err != nil {
		ctrl.logger.Error("token issuance failed",
			zap.String("user_id", user.ID),
			zap.Error(err),
		)
		return c.Redirect(ctrl.loginError("token_issue_failed"), fiber.StatusFound)
	}

	ctrl.logger.Info("sso login success",
		zap.String("user_id", user.ID),
		zap.String("email", user.Email),
		zap.Bool("is_superadmin", user.IsSuperAdmin),
	)

	// Redirect to /login — frontend reads query params, saves to localStorage, cleans URL
	return c.Redirect(ctrl.userRedirectURL(user, accessToken, refreshToken, expiresAt), fiber.StatusFound)
}

// ─── Token Refresh ────────────────────────────────────────────────────────────

// RefreshToken validates the refresh token, rotates both tokens, and returns
// the new pair in JSON. Tokens go in the body — never cookies.
//
// Body:   { "refresh_token": "..." }
// Response: { "success": true, "access_token": "...", "refresh_token": "...",
//
//	"expires_at": "RFC3339", "token_type": "Bearer" }
func (ctrl *Controller) RefreshToken(c *fiber.Ctx) error {
	var body struct {
		RefreshToken string `json:"refresh_token"`
	}
	if err := c.BodyParser(&body); err != nil || strings.TrimSpace(body.RefreshToken) == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "refresh_token is required",
		})
	}

	at, rt, expiresAt, err := ctrl.authSvc.RefreshTokens(c.Context(), body.RefreshToken)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"success": false,
			"message": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success":       true,
		"access_token":  at,
		"refresh_token": rt,
		"expires_at":    expiresAt.Format(time.RFC3339),
		"token_type":    "Bearer",
	})
}

// ─── Logout ───────────────────────────────────────────────────────────────────

// Logout blacklists the access token and removes both Redis keys.
// Frontend clears localStorage on its own after receiving the 200.
func (ctrl *Controller) Logout(c *fiber.Ctx) error {
	userID := utils.GetUserID(c)
	token := extractBearer(c)

	if userID != "" && token != "" {
		ctrl.authSvc.Logout(userID, token)
		ctrl.logger.Info("user logged out", zap.String("user_id", userID))
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Logged out successfully.",
	})
}

// ─── Is Super Admin ───────────────────────────────────────────────────────────

// IsSuperAdmin returns the current user's super-admin status.
// Two levels only: true or false — nothing in between.
func (ctrl *Controller) IsSuperAdmin(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"success":       true,
		"is_superadmin": utils.GetIsSuperAdmin(c),
	})
}

// ─── helpers ──────────────────────────────────────────────────────────────────

func (ctrl *Controller) loginError(code string) string {
	return fmt.Sprintf("/login?error=%s", url.QueryEscape(code))
}

func extractBearer(c *fiber.Ctx) string {
	h := c.Get("Authorization")
	if h == "" {
		return ""
	}
	parts := strings.SplitN(h, " ", 2)
	if len(parts) == 2 && strings.EqualFold(parts[0], "bearer") {
		return strings.TrimSpace(parts[1])
	}
	return ""
}

// ─── Dev-mode callback ──────────────────────────────────────────────────────

// devModeCallback is the development-only SSO bypass. It skips WSO2 entirely
// and signs in as the first user found in the database (the seeded admin user).
// Only active when APP_MODE=development.
func (ctrl *Controller) devModeCallback(c *fiber.Ctx) error {
	// Find the first active user in the DB (seeded by migrations.Seed)
	user, err := ctrl.authSvc.FindFirstUser(c.Context())
	if err != nil {
		ctrl.logger.Error("dev-mode: no user found in DB — run with SEED_DATA=true first", zap.Error(err))
		return c.Redirect(ctrl.loginError("no_seeded_user"), fiber.StatusFound)
	}

	// Issue real JWT tokens (stored in Redis just like production)
	accessToken, refreshToken, expiresAt, err := ctrl.authSvc.IssueTokens(user)
	if err != nil {
		ctrl.logger.Error("dev-mode: token issuance failed", zap.Error(err))
		return c.Redirect(ctrl.loginError("token_issue_failed"), fiber.StatusFound)
	}

	ctrl.logger.Info("dev-mode sso: signed in",
		zap.String("user_id", user.ID),
		zap.String("name", user.Name),
		zap.String("email", user.Email),
	)

	return c.Redirect(ctrl.userRedirectURL(user, accessToken, refreshToken, expiresAt), fiber.StatusFound)
}

// userRedirectURL builds the /login?token=...&name=...&... redirect URL.
// Used by both the real SSO callback and the dev-mode bypass.
func (ctrl *Controller) userRedirectURL(user *models.User, accessToken, refreshToken string, expiresAt time.Time) string {
	q := url.Values{}
	q.Set("token", accessToken)
	q.Set("refresh", refreshToken)
	q.Set("expires_at", expiresAt.Format(time.RFC3339))
	q.Set("id", user.ID)
	q.Set("name", user.Name)
	q.Set("email", user.Email)
	q.Set("rank", user.Rank)
	q.Set("is_head", user.IsHead)
	q.Set("unit", user.Unit)
	q.Set("tax_office", user.TaxOffice)
	q.Set("ir_no", user.IRNumber)
	return "/login?" + q.Encode()
}
