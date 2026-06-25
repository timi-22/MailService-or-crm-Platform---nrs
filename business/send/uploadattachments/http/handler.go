package http

import (
	"fmt"

	"email-service-app/business/send/uploadattachments"
	utils "email-service-app/infrastructure/helpers"

	"github.com/gofiber/fiber/v2"
)

// Handler adapts POST /api/v1/send-email/upload-attachments onto the use-case.
// It owns the multipart lifecycle — parsing the form, enforcing the count/size
// limits (passed in from config) and opening each file — then hands transport-
// free FileUpload readers to the use-case. The files stay open until the handler
// returns (the deferred closes fire after Execute has streamed them). Success is
// the legacy {success, attachments, total} shape.
func Handler(uc uploadattachments.UseCase, maxSize int64, maxFiles int) fiber.Handler {
	return func(c *fiber.Ctx) error {
		form, err := c.MultipartForm()
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"success": false,
				"message": "Invalid multipart form. Use files[] field for attachments.",
			})
		}

		files := form.File["files[]"]
		if len(files) == 0 {
			files = form.File["files"]
		}
		if len(files) == 0 {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"success": false,
				"message": "No files uploaded. Use files[] form field.",
			})
		}
		if len(files) > maxFiles {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"success": false,
				"message": fmt.Sprintf("Too many files. Maximum %d attachments per message.", maxFiles),
			})
		}

		var totalSize int64
		for _, fh := range files {
			totalSize += fh.Size
		}
		if totalSize > maxSize {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"success": false,
				"message": fmt.Sprintf("Total attachment size exceeds %.1f MB limit.", float64(maxSize)/(1024*1024)),
			})
		}

		uploads := make([]uploadattachments.FileUpload, 0, len(files))
		for _, fh := range files {
			f, err := fh.Open()
			if err != nil {
				return utils.SendError(c, fiber.StatusInternalServerError,
					"Failed to upload attachments: "+fmt.Sprintf("open file %s: %v", fh.Filename, err))
			}
			defer f.Close() //nolint:errcheck
			uploads = append(uploads, uploadattachments.FileUpload{
				FileName:    fh.Filename,
				ContentType: fh.Header.Get("Content-Type"),
				Size:        fh.Size,
				Content:     f,
			})
		}

		out, err := uc.Execute(c.UserContext(), uploadattachments.Input{
			UserID: utils.GetUserID(c),
			JobID:  c.FormValue("job_id", ""),
			Files:  uploads,
		})
		if err != nil {
			return utils.SendError(c, fiber.StatusInternalServerError, "Failed to upload attachments: "+err.Error())
		}

		return c.JSON(fiber.Map{
			"success":     true,
			"attachments": out.Results,
			"total":       len(out.Results),
		})
	}
}
