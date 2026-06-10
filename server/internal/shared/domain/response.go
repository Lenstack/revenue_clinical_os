package domain

import (
	"math"
	"time"

	"github.com/gofiber/fiber/v3"
)

// SuccessResponse is the standard success API envelope.
type SuccessResponse struct {
	Success   bool        `json:"success"`
	Data      interface{} `json:"data"`
	Meta      *Meta       `json:"meta,omitempty"`
	RequestID string      `json:"request_id"`
	Timestamp time.Time   `json:"timestamp"`
}

// ErrorResponse is the standard error API envelope.
type ErrorResponse struct {
	Success   bool        `json:"success"`
	Error     ErrorDetail `json:"error"`
	RequestID string      `json:"request_id"`
	Timestamp time.Time   `json:"timestamp"`
}

// ErrorDetail contains information about an error.
type ErrorDetail struct {
	Code    string       `json:"code"`
	Message string       `json:"message"`
	Details []FieldError `json:"details,omitempty"`
	TraceID string       `json:"trace_id,omitempty"`
}

// FieldError represents a validation error for a specific field.
type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// Meta contains pagination metadata.
type Meta struct {
	Page       int   `json:"page"`
	PageSize   int   `json:"page_size"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
	HasNext    bool  `json:"has_next"`
	HasPrev    bool  `json:"has_prev"`
}

// NewMeta creates pagination metadata.
func NewMeta(page, pageSize int, total int64) *Meta {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	totalPages := int(math.Ceil(float64(total) / float64(pageSize)))
	if totalPages < 1 {
		totalPages = 1
	}

	return &Meta{
		Page:       page,
		PageSize:   pageSize,
		Total:      total,
		TotalPages: totalPages,
		HasNext:    page < totalPages,
		HasPrev:    page > 1,
	}
}

// getRequestID extracts the request ID from Fiber context.
func getRequestID(c fiber.Ctx) string {
	if rid, ok := c.Locals("request_id").(string); ok {
		return rid
	}
	return ""
}

// getTraceID extracts a trace ID if available.
func getTraceID(c fiber.Ctx) string {
	if tid, ok := c.Locals("trace_id").(string); ok {
		return tid
	}
	return ""
}

// SendSuccess sends a standard success response.
func SendSuccess(c fiber.Ctx, data interface{}) error {
	return c.JSON(SuccessResponse{
		Success:   true,
		Data:      data,
		RequestID: getRequestID(c),
		Timestamp: time.Now().UTC(),
	})
}

// SendSuccessWithMeta sends a success response with pagination metadata.
func SendSuccessWithMeta(c fiber.Ctx, data interface{}, meta *Meta) error {
	return c.JSON(SuccessResponse{
		Success:   true,
		Data:      data,
		Meta:      meta,
		RequestID: getRequestID(c),
		Timestamp: time.Now().UTC(),
	})
}

// SendError sends a standard error response with the appropriate HTTP status.
func SendError(c fiber.Ctx, code string, message string, details []FieldError) error {
	if message == "" {
		message = ErrorCodeMessage(code)
	}

	status := ErrorCodeToHTTP(code)

	return c.Status(status).JSON(ErrorResponse{
		Success: false,
		Error: ErrorDetail{
			Code:    code,
			Message: message,
			Details: details,
			TraceID: getTraceID(c),
		},
		RequestID: getRequestID(c),
		Timestamp: time.Now().UTC(),
	})
}

// SendErrorWithStatus sends an error response with an explicit HTTP status.
func SendErrorWithStatus(c fiber.Ctx, code string, message string, status int, details []FieldError) error {
	if message == "" {
		message = ErrorCodeMessage(code)
	}

	return c.Status(status).JSON(ErrorResponse{
		Success: false,
		Error: ErrorDetail{
			Code:    code,
			Message: message,
			Details: details,
			TraceID: getTraceID(c),
		},
		RequestID: getRequestID(c),
		Timestamp: time.Now().UTC(),
	})
}

// SendPaginated sends a paginated success response.
func SendPaginated(c fiber.Ctx, data interface{}, page, pageSize int, total int64) error {
	meta := NewMeta(page, pageSize, total)
	return SendSuccessWithMeta(c, data, meta)
}
