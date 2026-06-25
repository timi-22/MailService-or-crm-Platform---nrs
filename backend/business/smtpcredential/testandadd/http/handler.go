package http

import (
	"email-service-app/business/smtpcredential/testandadd"
	"email-service-app/infrastructure/claims/useclaims"
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

// req mirrors the legacy AddRequest JSON exactly — note submission_port and
// smtp_password as the wire keys for port/password.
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

// Handler adapts POST /api/v1/dashboard/email-addresses/test-and-add onto the
// use-case. Every business failure (validation, failed probe, duplicate, save)
// maps to a 422 carrying the message, exactly as the legacy controller did.
func Handler(uc testandadd.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var b req
		if err := c.BodyParser(&b); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "message": "Invalid request body"})
		}

		out, err := uc.Execute(c.UserContext(), testandadd.Input{
			UserID:     utils.GetUserID(c),
			OfficeID:   useclaims.OfficeID(c),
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
		if err != nil {
			return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{"success": false, "message": err.Error()})
		}

		return c.Status(fiber.StatusCreated).JSON(fiber.Map{
			"success":     true,
			"message":     "Email address added and verified.",
			"test_result": out.TestResult,
			"data":        out.Credential,
		})
	}
}
