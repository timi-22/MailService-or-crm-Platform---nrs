package http

import (
	"errors"
	"fmt"
	"net/url"
	"time"

	"email-service-app/business/identity/ssocallback"

	"github.com/gofiber/fiber/v2"
)

// Handler adapts GET /api/v1/auth/sso/callback onto the use-case. Every failure
// path is a redirect to /login?error=<code>; success is a redirect to
// /login?token=…&refresh=…&… that the frontend reads into localStorage.
func Handler(uc ssocallback.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// WSO2 surfaced its own error — pass the code straight through.
		if wso2Err := c.Query("error"); wso2Err != "" {
			return c.Redirect(loginError(wso2Err), fiber.StatusFound)
		}

		code := c.Query("code")
		state := c.Query("state")
		if code == "" {
			return c.Redirect(loginError("missing_code"), fiber.StatusFound)
		}
		if state == "" {
			return c.Redirect(loginError("missing_state"), fiber.StatusFound)
		}

		out, err := uc.Execute(c.UserContext(), ssocallback.Input{Code: code, State: state})
		if err != nil {
			return c.Redirect(loginError(callbackErrorCode(err)), fiber.StatusFound)
		}

		// Redirect to /login — frontend reads query params, saves to localStorage,
		// cleans the URL.
		q := url.Values{}
		q.Set("token", out.Access)
		q.Set("refresh", out.Refresh)
		q.Set("expires_at", out.ExpiresAt.Format(time.RFC3339))
		q.Set("id", out.User.ID)
		q.Set("name", out.User.Name)
		q.Set("email", out.User.Email)
		q.Set("rank", out.User.Rank)
		q.Set("is_head", out.User.IsHead)
		q.Set("unit", out.User.Unit)
		q.Set("tax_office", out.User.TaxOffice)
		q.Set("ir_no", out.User.IRNumber)
		return c.Redirect("/login?"+q.Encode(), fiber.StatusFound)
	}
}

func loginError(code string) string {
	return fmt.Sprintf("/login?error=%s", url.QueryEscape(code))
}

// callbackErrorCode maps the use-case's typed errors to the legacy query codes.
func callbackErrorCode(err error) string {
	switch {
	case errors.Is(err, ssocallback.ErrInvalidState):
		return "invalid_state"
	case errors.Is(err, ssocallback.ErrNoSeededUser):
		return "no_seeded_user"
	case errors.Is(err, ssocallback.ErrCodeExchange):
		return "code_exchange_failed"
	case errors.Is(err, ssocallback.ErrUserInfo):
		return "userinfo_failed"
	case errors.Is(err, ssocallback.ErrUserNotFound):
		return "user_not_found"
	case errors.Is(err, ssocallback.ErrTokenIssue):
		return "token_issue_failed"
	default:
		return "login_failed"
	}
}
