package http

import (
	"strings"

	"email-service-app/business/send/dispatch"
	utils "email-service-app/infrastructure/helpers"
	"email-service-app/infrastructure/claims/useclaims"

	"github.com/gofiber/fiber/v2"
)

// Handler adapts POST /api/v1/send-email/dispatch onto the use-case. It performs
// the legacy field validation (sender_address/subject/body/recipients required,
// mode ∈ {single,bulk}) returning the verbatim 400 messages, then returns the
// legacy {success, job_id, total, sse_url, message} accepted envelope.
func Handler(uc dispatch.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var req struct {
			SenderID      string                   `json:"sender_id"`
			SenderAddress string                   `json:"sender_address"`
			ReplyTo       string                   `json:"reply_to"`
			Subject       string                   `json:"subject"`
			Body          string                   `json:"body"`
			Mode          string                   `json:"mode"`
			JobID         string                   `json:"job_id"`
			Total         int                      `json:"total"`
			Recipients    []map[string]interface{} `json:"recipients"`
			AttachmentIDs []string                 `json:"attachment_ids"`
		}
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "message": "Invalid request body"})
		}

		switch {
		case strings.TrimSpace(req.SenderAddress) == "":
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "message": "sender_address is required"})
		case strings.TrimSpace(req.Subject) == "":
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "message": "Subject is required"})
		case strings.TrimSpace(req.Body) == "":
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "message": "body is required"})
		case len(req.Recipients) == 0:
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "message": "No recipients"})
		}
		if req.Mode == "" {
			req.Mode = "single"
		}
		if req.Mode != "single" && req.Mode != "bulk" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "message": "mode must be single or bulk"})
		}

		out, err := uc.Execute(c.UserContext(), dispatch.Input{
			UserID:        utils.GetUserID(c),
			OfficeID:      useclaims.OfficeID(c),
			SenderID:      req.SenderID,
			SenderAddress: req.SenderAddress,
			ReplyTo:       req.ReplyTo,
			Subject:       req.Subject,
			Body:          req.Body,
			Mode:          req.Mode,
			JobID:         req.JobID,
			Total:         req.Total,
			Recipients:    req.Recipients,
			AttachmentIDs: req.AttachmentIDs,
		})
		if err != nil {
			return utils.SendError(c, fiber.StatusInternalServerError, "dispatch failed: "+err.Error())
		}

		return c.JSON(fiber.Map{
			"success": true,
			"job_id":  out.JobID,
			"total":   out.Total,
			"sse_url": out.SSEURL,
			"message": "Job accepted. Connect to SSE stream for real-time progress.",
		})
	}
}
