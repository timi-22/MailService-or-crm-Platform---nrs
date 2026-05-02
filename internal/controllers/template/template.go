// internal/controllers/template/template.go
package template_controller

import (
	"strings"
	"time"

	email_service  "email-service-app/internal/services/email"
	template_service "email-service-app/internal/services/template"
	"email-service-app/pkg/utils"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

type Controller struct {
	logger  *zap.Logger
	service *template_service.Service
}

func New(logger *zap.Logger, svc *template_service.Service) *Controller {
	return &Controller{logger: logger, service: svc}
}

// List — GET /api/v1/templates?scope=all|system|personal
// Matches mock: returns { success, templates, total }
func (c *Controller) List(ctx *fiber.Ctx) error {
	scope := ctx.Query("scope", "all")
	templates, err := c.service.ListByScope(ctx.Context(), utils.GetUserID(ctx), scope)
	if err != nil {
		return utils.SendError(ctx, fiber.StatusInternalServerError, err.Error())
	}
	return ctx.JSON(fiber.Map{
		"success":   true,
		"templates": templates,
		"total":     len(templates),
	})
}

// Get — GET /api/v1/templates/:id
func (c *Controller) Get(ctx *fiber.Ctx) error {
	t, err := c.service.GetByID(ctx.Context(), ctx.Params("id"))
	if err != nil {
		return ctx.Status(fiber.StatusNotFound).JSON(fiber.Map{"success": false, "message": "Not found"})
	}
	return ctx.JSON(fiber.Map{"success": true, "template": t})
}

// Create — POST /api/v1/templates
// Body: { name, subject, body, scope, tags[] }
func (c *Controller) Create(ctx *fiber.Ctx) error {
	var body struct {
		Name    string   `json:"name"`
		Subject string   `json:"subject"`
		Body    string   `json:"body"`
		Scope   string   `json:"scope"`
		Tags    []string `json:"tags"`
	}
	if err := ctx.BodyParser(&body); err != nil {
		return ctx.Status(400).JSON(fiber.Map{"success": false, "message": "Invalid request body"})
	}
	if strings.TrimSpace(body.Name) == "" || strings.TrimSpace(body.Subject) == "" || strings.TrimSpace(body.Body) == "" {
		return ctx.Status(400).JSON(fiber.Map{"success": false, "message": "name, subject and body are required"})
	}
	if body.Scope == "" {
		body.Scope = "personal"
	}
	if body.Scope != "personal" && body.Scope != "system" {
		return ctx.Status(400).JSON(fiber.Map{"success": false, "message": "scope must be personal or system"})
	}
	// Only super admins can create system templates
	if body.Scope == "system" && !utils.GetIsSuperAdmin(ctx) {
		return ctx.Status(403).JSON(fiber.Map{"success": false, "message": "Only super admins can create system templates"})
	}
	if body.Tags == nil {
		body.Tags = []string{}
	}

	t, err := c.service.Create(ctx.Context(), body.Name, body.Subject, body.Body, body.Scope, body.Tags, utils.GetUserID(ctx), utils.GetUserName(ctx), utils.GetIsSuperAdmin(ctx))
	if err != nil {
		return utils.SendError(ctx, fiber.StatusInternalServerError, err.Error())
	}
	return ctx.Status(201).JSON(fiber.Map{"success": true, "message": "Template created", "template": t})
}

// Update — PUT /api/v1/templates/:id
func (c *Controller) Update(ctx *fiber.Ctx) error {
	var body struct {
		Name    string   `json:"name"`
		Subject string   `json:"subject"`
		Body    string   `json:"body"`
		Scope   string   `json:"scope"`
		Tags    []string `json:"tags"`
	}
	if err := ctx.BodyParser(&body); err != nil {
		return ctx.Status(400).JSON(fiber.Map{"success": false, "message": "Invalid request body"})
	}

	t, err := c.service.Update(ctx.Context(), ctx.Params("id"), body.Name, body.Subject, body.Body, body.Scope, body.Tags, utils.GetIsSuperAdmin(ctx))
	if err != nil {
		code := fiber.StatusInternalServerError
		if err.Error() == "template not found" {
			code = fiber.StatusNotFound
		} else if strings.Contains(err.Error(), "only super admins") {
			code = fiber.StatusForbidden
		}
		return ctx.Status(code).JSON(fiber.Map{"success": false, "message": err.Error()})
	}
	return ctx.JSON(fiber.Map{"success": true, "message": "Updated", "template": t})
}

// Delete — DELETE /api/v1/templates/:id
func (c *Controller) Delete(ctx *fiber.Ctx) error {
	err := c.service.Delete(ctx.Context(), ctx.Params("id"), utils.GetIsSuperAdmin(ctx))
	if err != nil {
		code := fiber.StatusInternalServerError
		if err.Error() == "template not found" {
			code = fiber.StatusNotFound
		} else if strings.Contains(err.Error(), "only super admins") {
			code = fiber.StatusForbidden
		}
		return ctx.Status(code).JSON(fiber.Map{"success": false, "message": err.Error()})
	}
	return ctx.JSON(fiber.Map{"success": true, "message": "Deleted"})
}

// QueryDetails — GET /api/v1/templates/meta/query-details
// Returns the full merge-field list (params + date/month/year tokens).
func (c *Controller) QueryDetails(ctx *fiber.Ctx) error {
	return ctx.JSON(email_service.QueryDetails())
}

// Preview — POST /api/v1/templates/preview
// Body: { date_format? } → returns sample_data map for frontend preview.
func (c *Controller) Preview(ctx *fiber.Ctx) error {
	var body struct {
		DateFormat string `json:"date_format"`
	}
	_ = ctx.BodyParser(&body)
	sample := email_service.PreviewSampleData(body.DateFormat)
	df := body.DateFormat
	if df == "" {
		df = "02 Jan 2006"
	}
	return ctx.JSON(fiber.Map{
		"success":     true,
		"sample_data": sample,
		"date_format": df,
	})
}

// ─── helpers for template service ────────────────────────────────────────────

var _ = time.Now // keep import
