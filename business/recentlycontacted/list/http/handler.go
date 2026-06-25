// Package http is the recently-contacted list use-case's HTTP transport — the
// thin Fiber adapter that reads the authenticated identity + paging query,
// delegates to the pure use-case, and shapes the response
// ({ success, contacts, total }). It is the sanctioned framework-touching layer;
// the use-case it calls stays free of fiber.
package http

import (
	domain "email-service-app/business/_cores/models"
	"email-service-app/business/recentlycontacted/list"
	"email-service-app/infrastructure/claims/useclaims"
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

// Handler adapts GET /api/v1/recently-contacted?limit=&offset= onto the use-case,
// scoped to the caller's own contacts.
func Handler(uc list.UseCase) fiber.Handler {
	return func(c *fiber.Ctx) error {
		out, err := uc.Execute(c.UserContext(), list.Input{
			Scope:  domain.OfficeScope{National: useclaims.IsNational(c), OfficeIDs: useclaims.OfficeIDs(c)},
			Limit:  c.QueryInt("limit", 50),
			Offset: c.QueryInt("offset", 0),
		})
		if err != nil {
			return utils.SendError(c, fiber.StatusInternalServerError, err.Error())
		}
		return c.JSON(fiber.Map{
			"success":  true,
			"contacts": out.Contacts,
			"total":    len(out.Contacts),
		})
	}
}
