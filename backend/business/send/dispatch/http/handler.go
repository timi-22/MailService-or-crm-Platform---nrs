package http

import (
	"strings"
	"time"

	"email-service-app/business/_cores/models"
	"email-service-app/business/send/dispatch"
	"email-service-app/infrastructure/claims/useclaims"
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

// Handler adapts POST /api/v1/send-email/dispatch onto the use-case. It validates
// the required fields (sender_address/subject/body/recipients required, mode ∈
// {single,bulk}), then returns the {success, job_id, total, sse_url, scheduled,
// scheduled_at, message} accepted envelope. Recipients are the already-resolved,
// coverage-pruned taxpayers from the resolve-by-taxids / filters step; the use-case
// personalises each one's email from its taxpayer fields.
func Handler(uc dispatch.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var req struct {
			SenderID      string            `json:"sender_id"`
			SenderAddress string            `json:"sender_address"`
			ReplyTo       string            `json:"reply_to"`
			Subject       string            `json:"subject"`
			Body          string            `json:"body"`
			Mode          string            `json:"mode"`
			JobID         string            `json:"job_id"`
			Total         int               `json:"total"`
			RecipientType string            `json:"recipient_type"`
			Recipients    []models.Taxpayer `json:"recipients"`
			ScheduledAt   *time.Time        `json:"scheduled_at"`
			AttachmentIDs []string          `json:"attachment_ids"`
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
			RecipientType: req.RecipientType,
			Recipients:    req.Recipients,
			ScheduledAt:   req.ScheduledAt,
			AttachmentIDs: req.AttachmentIDs,
		})
		if err != nil {
			// A bad schedule window is the caller's fault (400); everything else is 500.
			if strings.Contains(err.Error(), "scheduled_at") {
				return utils.SendError(c, fiber.StatusBadRequest, err.Error())
			}
			return utils.SendError(c, fiber.StatusInternalServerError, "dispatch failed: "+err.Error())
		}

		message := "Job accepted. Connect to SSE stream for real-time progress."
		if out.Scheduled {
			message = "Send scheduled. Jobs will be delivered at the scheduled time."
		}
		return c.JSON(fiber.Map{
			"success":      true,
			"job_id":       out.JobID,
			"total":        out.Total,
			"sse_url":      out.SSEURL,
			"scheduled":    out.Scheduled,
			"scheduled_at": out.ScheduledAt,
			"message":      message,
		})
	}
}
