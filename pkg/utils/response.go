// pkg/utils/response.go

package utils

import (
	"net/http"
	"time"

	"github.com/gofiber/fiber/v2"
)

// Response is the standard API response envelope.
// The frontend (AuthManager.authRequest) checks `json.success` (boolean).
// We also keep `status` (string) for backward compatibility.
type Response struct {
	Success    bool        `json:"success"`
	Status     string      `json:"status"`
	StatusCode int         `json:"statusCode"`
	Message    string      `json:"message"`
	Error      interface{} `json:"error,omitempty"`
	Data       interface{} `json:"data,omitempty"`
	Pagination interface{} `json:"pagination,omitempty"`
	Timestamp  int64       `json:"timestamp"`
}

// PaginationMeta holds page / limit / total metadata.
type PaginationMeta struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"totalPages"`
}

// BuildErrorResponse constructs an error Response (used by middleware).
func BuildErrorResponse(code int, status, message string, detail interface{}, _ interface{}) *Response {
	return &Response{
		Success:    false,
		Status:     status,
		StatusCode: code,
		Message:    message,
		Error:      detail,
		Timestamp:  now(),
	}
}

// SendSuccess sends HTTP 200 with data.
func SendSuccess(c *fiber.Ctx, data interface{}) error {
	return c.Status(http.StatusOK).JSON(&Response{
		Success: true, Status: "success", StatusCode: http.StatusOK,
		Message: "Operation successful", Data: data, Timestamp: now(),
	})
}

// SendSuccessWithPagination sends HTTP 200 with data and pagination metadata.
func SendSuccessWithPagination(c *fiber.Ctx, data interface{}, pagination *PaginationMeta) error {
	return c.Status(http.StatusOK).JSON(&Response{
		Success: true, Status: "success", StatusCode: http.StatusOK,
		Message: "Operation successful", Data: data, Pagination: pagination, Timestamp: now(),
	})
}

// SendCreated sends HTTP 201 with data.
func SendCreated(c *fiber.Ctx, data interface{}) error {
	return c.Status(http.StatusCreated).JSON(&Response{
		Success: true, Status: "success", StatusCode: http.StatusCreated,
		Message: "Resource created successfully", Data: data, Timestamp: now(),
	})
}

// SendError sends an error response with the given HTTP status code.
func SendError(c *fiber.Ctx, statusCode int, message string) error {
	return c.Status(statusCode).JSON(&Response{
		Success: false, Status: "error", StatusCode: statusCode,
		Message: message, Timestamp: now(),
	})
}

// GlobalErrorHandler is the Fiber global error handler.
func GlobalErrorHandler(c *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	msg := "Internal server error"
	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
		msg = e.Message
	}
	return c.Status(code).JSON(&Response{
		Success: false, Status: "error", StatusCode: code,
		Message: msg, Timestamp: now(),
	})
}

func now() int64 { return time.Now().Unix() }
