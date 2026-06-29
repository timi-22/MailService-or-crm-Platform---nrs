// Package http is the SMS/RCS dispatch use-case's HTTP transport — the thin
// Fiber adapter that validates the request, resolves the auth context, delegates
// to the pure use-case and shapes the accepted envelope. It is the only
// framework-touching layer here; the use-case it calls stays free of fiber.
package http

import (
	"errors"

	"email-service-app/business/_cores/models"
	"email-service-app/business/send/sendmessage"
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

// Handler adapts POST /api/v1/send-message/dispatch onto the use-case. It
// validates channel ∈ {sms,rcs} and a non-empty recipient list with verbatim 400
// messages, then returns the accepted {success, job_id, total, sse_url, message}
// envelope.
func Handler(uc sendmessage.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var req struct {
			Tag         string                  `json:"campaign_tag"`
			Channel     string                  `json:"channel"`
			Provider    string                  `json:"provider"`
			Sender      string                  `json:"sender"`
			ContentType string                  `json:"content_type"`
			Text        string                  `json:"text"`
			RCS         *models.RCSMessage      `json:"rcs"`
			Recipients  []sendmessage.Recipient `json:"recipients"`
			JobID       string                  `json:"job_id"`
		}
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "message": "Invalid request body"})
		}

		if req.Channel != "sms" && req.Channel != "rcs" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "message": "channel must be sms or rcs"})
		}
		if len(req.Recipients) == 0 {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "message": "No recipients"})
		}

		out, err := uc.Execute(c.UserContext(), sendmessage.Input{
			UserID:      utils.GetUserID(c),
			Tag:         req.Tag,
			Channel:     req.Channel,
			Provider:    req.Provider,
			Sender:      req.Sender,
			ContentType: req.ContentType,
			Text:        req.Text,
			RCS:         req.RCS,
			Recipients:  req.Recipients,
			JobID:       req.JobID,
		})
		switch {
		case err == nil:
		case errors.Is(err, sendmessage.ErrInvalidRCS):
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "message": err.Error()})
		case errors.Is(err, sendmessage.ErrEmptyText):
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "message": "text is required"})
		case errors.Is(err, sendmessage.ErrInvalidChannel):
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "message": "channel must be sms or rcs"})
		default:
			return utils.SendError(c, fiber.StatusInternalServerError, "dispatch failed: "+err.Error())
		}

		return c.Status(fiber.StatusAccepted).JSON(fiber.Map{
			"success":     true,
			"job_id":      out.JobID,
			"total":       out.Total,
			"sse_url":     out.SSEURL,
			"campaign_id": out.CampaignID,
			"message":     "Messages queued",
		})
	}
}
