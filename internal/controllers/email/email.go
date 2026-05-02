// internal/controllers/email/email.go
package email_controller

import (
	"fmt"
	"strings"

	email_service "email-service-app/internal/services/email"
	"email-service-app/pkg/config"
	"email-service-app/pkg/utils"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

type Controller struct {
	logger  *zap.Logger
	service *email_service.Service
}

func New(logger *zap.Logger, svc *email_service.Service) *Controller {
	return &Controller{logger: logger, service: svc}
}

// ListSenders — GET /api/v1/send-email/senders
func (c *Controller) ListSenders(ctx *fiber.Ctx) error {
	senders, err := c.service.ListSenders(ctx.Context(), utils.GetUserID(ctx))
	if err != nil {
		return utils.SendError(ctx, fiber.StatusInternalServerError, err.Error())
	}
	return ctx.JSON(fiber.Map{"success": true, "senders": senders})
}

// SearchRecipients — GET /api/v1/send-email/search-recipients?q=...&limit=20
func (c *Controller) SearchRecipients(ctx *fiber.Ctx) error {
	q := strings.TrimSpace(ctx.Query("q", ""))
	limit := ctx.QueryInt("limit", 20)
	if limit < 1 || limit > 200 {
		limit = 20
	}
	recipients, err := c.service.SearchRecipients(ctx.Context(), q, limit)
	if err != nil {
		return utils.SendError(ctx, fiber.StatusInternalServerError, err.Error())
	}
	return ctx.JSON(fiber.Map{
		"success":    true,
		"recipients": recipients,
		"total":      len(recipients),
	})
}

// ValidateRecipients — POST /api/v1/send-email/validate-recipients
func (c *Controller) ValidateRecipients(ctx *fiber.Ctx) error {
	var body struct {
		Emails []string `json:"emails"`
	}
	if err := ctx.BodyParser(&body); err != nil || len(body.Emails) == 0 {
		return ctx.Status(400).JSON(fiber.Map{
			"success": false,
			"message": "emails array is required",
		})
	}
	valid, invalid := c.service.ValidateRecipients(ctx.Context(), body.Emails)
	return ctx.JSON(fiber.Map{
		"success":       true,
		"valid":         valid,
		"invalid":       invalid,
		"valid_count":   len(valid),
		"invalid_count": len(invalid),
	})
}

// UploadAttachments — POST /api/v1/send-email/upload-attachments
//
// Accepts multipart file uploads. Files are stored in MinIO and metadata
// is saved to the attachments table. The returned attachment IDs are then
// included in the dispatch request so the worker can fetch the actual
// bytes from MinIO and send them inline (not as links).
//
// Form fields:
//   - files[]   : one or more files (max 5 files, 5.5 MB total per message)
//   - job_id    : the job ID to associate attachments with (optional, for pre-upload)
//
// Returns: { success, attachments: [{id, file_name, file_size, object_key}] }
func (c *Controller) UploadAttachments(ctx *fiber.Ctx) error {
	cfg := config.GetConfig()
	maxSize := cfg.Attachment.MaxSizeBytes // 5.5 MB (5767168)
	maxFiles := cfg.Attachment.MaxCount    // 5

	form, err := ctx.MultipartForm()
	if err != nil {
		return ctx.Status(400).JSON(fiber.Map{
			"success": false,
			"message": "Invalid multipart form. Use files[] field for attachments.",
		})
	}

	files := form.File["files[]"]
	if len(files) == 0 {
		// Also try "files" without brackets
		files = form.File["files"]
	}
	if len(files) == 0 {
		return ctx.Status(400).JSON(fiber.Map{
			"success": false,
			"message": "No files uploaded. Use files[] form field.",
		})
	}
	if len(files) > maxFiles {
		return ctx.Status(400).JSON(fiber.Map{
			"success": false,
			"message": fmt.Sprintf("Too many files. Maximum %d attachments per message.", maxFiles),
		})
	}

	// Validate total size
	var totalSize int64
	for _, fh := range files {
		totalSize += fh.Size
	}
	if totalSize > maxSize {
		return ctx.Status(400).JSON(fiber.Map{
			"success": false,
			"message": fmt.Sprintf("Total attachment size exceeds %.1f MB limit.", float64(maxSize)/(1024*1024)),
		})
	}

	jobID := ctx.FormValue("job_id", "")
	userID := utils.GetUserID(ctx)

	results, err := c.service.UploadAttachments(ctx.Context(), userID, jobID, files)
	if err != nil {
		c.logger.Error("attachment upload failed", zap.Error(err))
		return utils.SendError(ctx, fiber.StatusInternalServerError, "Failed to upload attachments: "+err.Error())
	}

	return ctx.JSON(fiber.Map{
		"success":     true,
		"attachments": results,
		"total":       len(results),
	})
}

// Dispatch — POST /api/v1/send-email/dispatch
func (c *Controller) Dispatch(ctx *fiber.Ctx) error {
	var req email_service.DispatchRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(fiber.Map{"success": false, "message": "Invalid request body"})
	}

	switch {
	case strings.TrimSpace(req.SenderAddress) == "":
		return ctx.Status(400).JSON(fiber.Map{"success": false, "message": "sender_address is required"})
	case strings.TrimSpace(req.Subject) == "":
		return ctx.Status(400).JSON(fiber.Map{"success": false, "message": "Subject is required"})
	case strings.TrimSpace(req.Body) == "":
		return ctx.Status(400).JSON(fiber.Map{"success": false, "message": "body is required"})
	case len(req.Recipients) == 0:
		return ctx.Status(400).JSON(fiber.Map{"success": false, "message": "No recipients"})
	}
	if req.Mode == "" {
		req.Mode = "single"
	}
	if req.Mode != "single" && req.Mode != "bulk" {
		return ctx.Status(400).JSON(fiber.Map{"success": false, "message": "mode must be single or bulk"})
	}

	userID := utils.GetUserID(ctx)
	jobID, sseURL, total, err := c.service.Dispatch(ctx.Context(), userID, &req)
	if err != nil {
		c.logger.Error("dispatch failed", zap.String("user_id", userID), zap.Error(err))
		return utils.SendError(ctx, fiber.StatusInternalServerError, "dispatch failed: "+err.Error())
	}

	return ctx.JSON(fiber.Map{
		"success": true,
		"job_id":  jobID,
		"total":   total,
		"sse_url": sseURL,
		"message": "Job accepted. Connect to SSE stream for real-time progress.",
	})
}
