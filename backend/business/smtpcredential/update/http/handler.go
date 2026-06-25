package http

import (
	"errors"

	"email-service-app/business/smtpcredential/update"
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

// req mirrors the legacy UpdateRequest JSON — submission_port / smtp_password are
// the wire keys for port/password; a blank smtp_password keeps the existing one.
type req struct {
	SenderName string `json:"sender_name"`
	Address    string `json:"address"`
	ReplyTo    string `json:"reply_to"`
	MailServer string `json:"mail_server"`
	Port       int    `json:"submission_port"`
	TLSMode    string `json:"tls_mode"`
	Username   string `json:"username"`
	Password   string `json:"smtp_password"`
	IsDefault  bool   `json:"is_default"`
}

// Handler adapts PUT /api/v1/dashboard/email-addresses/:id onto the use-case.
func Handler(uc update.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var b req
		if err := c.BodyParser(&b); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "message": "Invalid request body"})
		}

		out, err := uc.Execute(c.UserContext(), update.Input{
			UserID:     utils.GetUserID(c),
			CredID:     c.Params("id"),
			SenderName: b.SenderName,
			Address:    b.Address,
			ReplyTo:    b.ReplyTo,
			MailServer: b.MailServer,
			Port:       b.Port,
			TLSMode:    b.TLSMode,
			Username:   b.Username,
			Password:   b.Password,
			IsDefault:  b.IsDefault,
		})
		switch {
		case err == nil:
		case errors.Is(err, update.ErrNotFound):
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"success": false, "message": err.Error()})
		case errors.Is(err, update.ErrNotAuthorisedEdit):
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"success": false, "message": err.Error()})
		default:
			return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{"success": false, "message": err.Error()})
		}

		resp := fiber.Map{
			"success": true,
			"message": "Changes saved.",
			"data":    out.Credential,
		}
		if out.PasswordChanged {
			resp["password_changed"] = true
		}
		if out.TestResult != "" {
			resp["test_result"] = out.TestResult
		}
		return c.JSON(resp)
	}
}
