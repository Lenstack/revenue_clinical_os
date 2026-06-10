package domain

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

func setupTestApp() *fiber.App {
	app := fiber.New()
	app.Use(func(c fiber.Ctx) error {
		c.Locals("request_id", uuid.New().String())
		return c.Next()
	})
	return app
}

func TestSendSuccess(t *testing.T) {
	app := setupTestApp()
	app.Get("/test", func(c fiber.Ctx) error {
		return SendSuccess(c, map[string]string{"key": "value"})
	})

	req := httptest.NewRequest("GET", "/test", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}

	if resp.StatusCode != 200 {
		t.Errorf("StatusCode = %d, want 200", resp.StatusCode)
	}

	var body SuccessResponse
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("json.Decode() error = %v", err)
	}

	if !body.Success {
		t.Error("Success should be true")
	}
	if body.RequestID == "" {
		t.Error("RequestID should not be empty")
	}
	if body.Timestamp.IsZero() {
		t.Error("Timestamp should not be zero")
	}
	if body.Meta != nil {
		t.Error("Meta should be nil for non-paginated response")
	}
}

func TestSendError(t *testing.T) {
	app := setupTestApp()
	app.Get("/test", func(c fiber.Ctx) error {
		return SendError(c, ErrAuthInvalidCredentials, "Invalid email or password", nil)
	})

	req := httptest.NewRequest("GET", "/test", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}

	if resp.StatusCode != 401 {
		t.Errorf("StatusCode = %d, want 401", resp.StatusCode)
	}

	var body ErrorResponse
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("json.Decode() error = %v", err)
	}

	if body.Success {
		t.Error("Success should be false")
	}
	if body.Error.Code != ErrAuthInvalidCredentials {
		t.Errorf("Error.Code = %q, want %q", body.Error.Code, ErrAuthInvalidCredentials)
	}
	if body.Error.Message != "Invalid email or password" {
		t.Errorf("Error.Message = %q, want %q", body.Error.Message, "Invalid email or password")
	}
}

func TestSendErrorWithDefaultMessage(t *testing.T) {
	app := setupTestApp()
	app.Get("/test", func(c fiber.Ctx) error {
		return SendError(c, ErrRateLimit, "", nil)
	})

	req := httptest.NewRequest("GET", "/test", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}

	if resp.StatusCode != 429 {
		t.Errorf("StatusCode = %d, want 429", resp.StatusCode)
	}

	var body ErrorResponse
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("json.Decode() error = %v", err)
	}

	if body.Error.Code != ErrRateLimit {
		t.Errorf("Error.Code = %q, want %q", body.Error.Code, ErrRateLimit)
	}
	if body.Error.Message != "Rate limit exceeded" {
		t.Errorf("Error.Message = %q, want %q", body.Error.Message, "Rate limit exceeded")
	}
}

func TestSendErrorWithDetails(t *testing.T) {
	app := setupTestApp()
	app.Get("/test", func(c fiber.Ctx) error {
		return SendError(c, ErrValidationFailed, "Validation failed", []FieldError{
			{Field: "email", Message: "Email is required"},
			{Field: "password", Message: "Password must be at least 8 characters"},
		})
	})

	req := httptest.NewRequest("GET", "/test", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}

	var body ErrorResponse
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("json.Decode() error = %v", err)
	}

	if len(body.Error.Details) != 2 {
		t.Fatalf("Expected 2 field errors, got %d", len(body.Error.Details))
	}
	if body.Error.Details[0].Field != "email" {
		t.Errorf("Details[0].Field = %q, want %q", body.Error.Details[0].Field, "email")
	}
}

func TestSendPaginated(t *testing.T) {
	app := setupTestApp()
	app.Get("/test", func(c fiber.Ctx) error {
		data := []string{"a", "b", "c"}
		return SendPaginated(c, data, 1, 10, 3)
	})

	req := httptest.NewRequest("GET", "/test", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}

	var body SuccessResponse
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("json.Decode() error = %v", err)
	}

	if body.Meta == nil {
		t.Fatal("Meta should not be nil")
	}
	if body.Meta.Page != 1 {
		t.Errorf("Page = %d, want 1", body.Meta.Page)
	}
	if body.Meta.PageSize != 10 {
		t.Errorf("PageSize = %d, want 10", body.Meta.PageSize)
	}
	if body.Meta.Total != 3 {
		t.Errorf("Total = %d, want 3", body.Meta.Total)
	}
	if body.Meta.TotalPages != 1 {
		t.Errorf("TotalPages = %d, want 1", body.Meta.TotalPages)
	}
	if body.Meta.HasNext {
		t.Error("HasNext should be false")
	}
	if body.Meta.HasPrev {
		t.Error("HasPrev should be false")
	}
}

func TestSendPaginated_MultiplePages(t *testing.T) {
	app := setupTestApp()
	app.Get("/test", func(c fiber.Ctx) error {
		data := make([]string, 25)
		return SendPaginated(c, data, 1, 10, 25)
	})

	req := httptest.NewRequest("GET", "/test", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}

	var body SuccessResponse
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("json.Decode() error = %v", err)
	}

	if body.Meta.TotalPages != 3 {
		t.Errorf("TotalPages = %d, want 3", body.Meta.TotalPages)
	}
	if !body.Meta.HasNext {
		t.Error("HasNext should be true for page 1 of 3")
	}
	if body.Meta.HasPrev {
		t.Error("HasPrev should be false for page 1")
	}

	// Page 3 should have HasNext=false, HasPrev=true
	app2 := setupTestApp()
	app2.Get("/test3", func(c fiber.Ctx) error {
		return SendPaginated(c, []string{}, 3, 10, 25)
	})

	req3 := httptest.NewRequest("GET", "/test3", nil)
	resp3, _ := app2.Test(req3)

	var body3 SuccessResponse
	json.NewDecoder(resp3.Body).Decode(&body3)

	if body3.Meta.HasNext {
		t.Error("HasNext should be false for page 3 of 3")
	}
	if !body3.Meta.HasPrev {
		t.Error("HasPrev should be true for page 3")
	}
}

func TestNewMeta(t *testing.T) {
	tests := []struct {
		name          string
		page, size    int
		total         int64
		wantPages     int
		wantHasNext   bool
		wantHasPrev   bool
	}{
		{"first of 1", 1, 10, 5, 1, false, false},
		{"first of 3", 1, 10, 25, 3, true, false},
		{"middle of 3", 2, 10, 25, 3, true, true},
		{"last of 3", 3, 10, 25, 3, false, true},
		{"empty", 1, 10, 0, 1, false, false},
		{"single item", 1, 10, 1, 1, false, false},
		{"exact last page", 2, 10, 20, 2, false, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			meta := NewMeta(tt.page, tt.size, tt.total)
			if meta.TotalPages != tt.wantPages {
				t.Errorf("TotalPages = %d, want %d", meta.TotalPages, tt.wantPages)
			}
			if meta.HasNext != tt.wantHasNext {
				t.Errorf("HasNext = %v, want %v", meta.HasNext, tt.wantHasNext)
			}
			if meta.HasPrev != tt.wantHasPrev {
				t.Errorf("HasPrev = %v, want %v", meta.HasPrev, tt.wantHasPrev)
			}
		})
	}
}

func TestSendSuccessWithMeta(t *testing.T) {
	app := setupTestApp()
	app.Get("/test", func(c fiber.Ctx) error {
		meta := NewMeta(2, 20, 100)
		return SendSuccessWithMeta(c, []string{"data"}, meta)
	})

	req := httptest.NewRequest("GET", "/test", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}

	var body SuccessResponse
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("json.Decode() error = %v", err)
	}

	if !body.Success {
		t.Error("Success should be true")
	}
	if body.Meta == nil {
		t.Fatal("Meta should not be nil")
	}
	if body.Meta.Page != 2 {
		t.Errorf("Page = %d, want 2", body.Meta.Page)
	}
}

func TestSendErrorWithStatus(t *testing.T) {
	app := setupTestApp()
	app.Get("/test", func(c fiber.Ctx) error {
		return SendErrorWithStatus(c, ErrInternalServer, "Custom server error", 502, nil)
	})

	req := httptest.NewRequest("GET", "/test", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}

	if resp.StatusCode != 502 {
		t.Errorf("StatusCode = %d, want 502", resp.StatusCode)
	}

	var body ErrorResponse
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("json.Decode() error = %v", err)
	}

	if body.Error.Code != ErrInternalServer {
		t.Errorf("Error.Code = %q, want %q", body.Error.Code, ErrInternalServer)
	}
}

func TestResponseRequestID(t *testing.T) {
	app := fiber.New()
	expectedID := "test-request-id-123"
	app.Use(func(c fiber.Ctx) error {
		c.Locals("request_id", expectedID)
		return c.Next()
	})
	app.Get("/test", func(c fiber.Ctx) error {
		return SendSuccess(c, "data")
	})

	req := httptest.NewRequest("GET", "/test", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}

	var body SuccessResponse
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("json.Decode() error = %v", err)
	}

	if body.RequestID != expectedID {
		t.Errorf("RequestID = %q, want %q", body.RequestID, expectedID)
	}
}
