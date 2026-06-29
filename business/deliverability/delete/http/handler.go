// Package http is the delete-address use-case's HTTP transport — the thin Fiber adapter
// behind DELETE /api/v1/deliverability/:id. Admin-only (gated at the router). The :id path
// segment is the ledger key, i.e. the email address (URL-encoded by the client); it is
// defensively unescaped here so a raw or percent-encoded address both resolve. A miss maps
// to 404; success returns a plain confirmation.
package http

import (
	"errors"
	"net/url"
	"strings"

	"email-service-app/business/deliverability/_shared/contracts"
	deliverabilitydelete "email-service-app/business/deliverability/delete"
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

// Handler adapts DELETE /api/v1/deliverability/:id onto the use-case.
func Handler(uc deliverabilitydelete.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		address := c.Params("id")
		if dec, err := url.PathUnescape(address); err == nil {
			address = dec
		}
		address = strings.TrimSpace(address)
		if address == "" {
			return utils.SendError(c, fiber.StatusBadRequest, "address is required")
		}

		err := uc.Execute(c.UserContext(), deliverabilitydelete.Input{Email: address})
		if err != nil {
			if errors.Is(err, contracts.ErrEntryNotFound) {
				return utils.SendError(c, fiber.StatusNotFound, err.Error())
			}
			return utils.SendError(c, fiber.StatusInternalServerError, err.Error())
		}
		return c.JSON(fiber.Map{"success": true, "message": "Address removed from the deliverability ledger."})
	}
}
