// internal/controllers/smtp_cred/smtp_cred.go
package smtp_cred_controller

import (
	smtp_cred_service "email-service-app/internal/services/smtp_cred"
	"email-service-app/pkg/utils"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

type Controller struct {
	logger  *zap.Logger
	service *smtp_cred_service.Service
}

func New(logger *zap.Logger, svc *smtp_cred_service.Service) *Controller {
	return &Controller{logger: logger, service: svc}
}

// List — GET /api/v1/dashboard/email-addresses?limit=N
// Returns all credentials. Backend fields are hidden by json:"-" on the model.
func (ctrl *Controller) List(c *fiber.Ctx) error {
	creds, err := ctrl.service.List(c.Context())
	if err != nil {
		return utils.SendError(c, fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": creds})
}

// GetByID — GET /api/v1/dashboard/email-addresses/:id
func (ctrl *Controller) GetByID(c *fiber.Ctx) error {
	cred, err := ctrl.service.GetByID(c.Context(), utils.GetUserID(c), c.Params("id"))
	if err != nil {
		code := fiber.StatusNotFound
		if err.Error() == "not authorised" {
			code = fiber.StatusForbidden
		}
		return utils.SendError(c, code, err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": cred})
}

// TestAndAdd — POST /api/v1/dashboard/email-addresses/test-and-add
//
// Body (JSON):
//
//	{
//	  "sender_name":  "NRS Admin",
//	  "address":      "admin@nrs.gov.ng",
//	  "reply_to":     "noreply@nrs.gov.ng",   // optional
//	  "mail_server":  "smtp.office365.com",
//	  "port":         587,                     // optional, defaults by tls_mode
//	  "tls_mode":     "STARTTLS",              // STARTTLS | SSL | NONE
//	  "username":     "admin@nrs.gov.ng",      // optional, defaults to address
//	  "smtp_password":"your-app-password",
//	  "is_default":   false
//	}
//
// The server is contacted BEFORE saving. If the connection or auth fails,
// a 422 is returned with a diagnostic message — nothing is persisted.
func (ctrl *Controller) TestAndAdd(c *fiber.Ctx) error {
	var req smtp_cred_service.AddRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "Invalid request body",
		})
	}

	cred, result, err := ctrl.service.TestAndAdd(c.Context(), utils.GetUserID(c), &req)
	if err != nil {
		ctrl.logger.Warn("smtp_cred: test-and-add failed",
			zap.String("address", req.Address),
			zap.Error(err),
		)
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
			"success": false,
			"message": err.Error(),
		})
	}

	ctrl.logger.Info("smtp_cred: added",
		zap.String("address", cred.Address),
		zap.String("server",  cred.MailServer),
		zap.String("user_id", cred.UserID),
	)

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"success":     true,
		"message":     "Email address added and verified.",
		"test_result": result.Message,
		"data":        cred,
	})
}

// Update — PUT /api/v1/dashboard/email-addresses/:id
//
// Body fields are all optional — only supplied fields are changed.
// If server, port, tls_mode, or password changes, a re-test is performed first.
// Blank smtp_password means "keep the existing password".
func (ctrl *Controller) Update(c *fiber.Ctx) error {
	var req smtp_cred_service.UpdateRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "Invalid request body",
		})
	}

	cred, result, err := ctrl.service.Update(
		c.Context(),
		utils.GetUserID(c),
		c.Params("id"),
		&req,
	)
	if err != nil {
		code := fiber.StatusUnprocessableEntity
		if err.Error() == "credential not found" {
			code = fiber.StatusNotFound
		} else if err.Error() == "not authorised to edit this credential" {
			code = fiber.StatusForbidden
		}
		return c.Status(code).JSON(fiber.Map{
			"success": false,
			"message": err.Error(),
		})
	}

	resp := fiber.Map{
		"success": true,
		"message": "Changes saved.",
		"data":    cred,
	}
	if result.PasswordChanged {
		resp["password_changed"] = true
	}
	if result.Message != "" {
		resp["test_result"] = result.Message
	}
	return c.JSON(resp)
}
