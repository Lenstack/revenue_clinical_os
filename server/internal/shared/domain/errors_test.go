package domain

import (
	"testing"
)

func TestErrorCodeToHTTP(t *testing.T) {
	tests := []struct {
		code     string
		expected int
	}{
		{ErrAuthInvalidCredentials, 401},
		{ErrAuthTokenExpired, 401},
		{ErrAuthInsufficientPerms, 403},
		{ErrAuthAccountLocked, 423},
		{ErrValidationFailed, 400},
		{ErrValidationRequired, 400},
		{ErrNotFound, 404},
		{ErrConflict, 409},
		{ErrAppointmentConflict, 409},
		{ErrPatientBlacklisted, 403},
		{ErrInvoicePaid, 409},
		{ErrInsufficientStock, 409},
		{ErrSlotAlreadyBooked, 409},
		{ErrPlanLimitReached, 403},
		{ErrAgentNotAvailable, 403},
		{ErrAgentCircuitOpen, 503},
		{ErrAgentTaskNotFound, 404},
		{ErrAgentMaxConcurrent, 429},
		{ErrAgentOptedOut, 403},
		{ErrAgentEscalationRequired, 202},
		{ErrInternalServer, 500},
		{ErrRateLimit, 429},
		{"UNKNOWN_CODE", 400},
	}

	for _, tt := range tests {
		t.Run(tt.code, func(t *testing.T) {
			got := ErrorCodeToHTTP(tt.code)
			if got != tt.expected {
				t.Errorf("ErrorCodeToHTTP(%q) = %d, want %d", tt.code, got, tt.expected)
			}
		})
	}
}

func TestErrorCodeMessage(t *testing.T) {
	tests := []struct {
		code     string
		expected string
	}{
		{ErrAuthInvalidCredentials, "Invalid credentials"},
		{ErrAuthTokenExpired, "Token has expired"},
		{ErrInternalServer, "Internal server error"},
		{ErrRateLimit, "Rate limit exceeded"},
		{ErrNotFound, "Resource not found"},
		{ErrAgentCircuitOpen, "Agent circuit breaker is open"},
		{"UNKNOWN_CODE", "Unknown error"},
	}

	for _, tt := range tests {
		t.Run(tt.code, func(t *testing.T) {
			got := ErrorCodeMessage(tt.code)
			if got != tt.expected {
				t.Errorf("ErrorCodeMessage(%q) = %q, want %q", tt.code, got, tt.expected)
			}
		})
	}
}

func TestAllErrorCodesUnique(t *testing.T) {
	codes := map[string]bool{
		ErrAuthInvalidCredentials: true,
		ErrAuthTokenExpired:       true,
		ErrAuthInsufficientPerms:  true,
		ErrAuth2FARequired:        true,
		ErrAuthAccountLocked:      true,
		ErrValidationFailed:       true,
		ErrValidationRequired:     true,
		ErrNotFound:               true,
		ErrConflict:               true,
		ErrAppointmentConflict:    true,
		ErrPatientBlacklisted:     true,
		ErrInvoicePaid:            true,
		ErrInsufficientStock:      true,
		ErrSlotAlreadyBooked:      true,
		ErrPlanLimitReached:       true,
		ErrAgentNotAvailable:      true,
		ErrAgentCircuitOpen:       true,
		ErrAgentTaskNotFound:      true,
		ErrAgentMaxConcurrent:     true,
		ErrAgentOptedOut:          true,
		ErrAgentEscalationRequired: true,
		ErrInternalServer:         true,
		ErrRateLimit:              true,
	}

	if len(codes) != 23 {
		t.Errorf("Expected 23 unique error codes, got %d", len(codes))
	}
}

func TestHTTPStatusCoverage(t *testing.T) {
	// Verify all major HTTP status codes are covered
	statusCodes := map[int]bool{}
	for _, code := range []string{
		ErrAuthInvalidCredentials, ErrAuthTokenExpired, ErrAuthInsufficientPerms,
		ErrAuthAccountLocked, ErrValidationFailed, ErrNotFound, ErrConflict,
		ErrAppointmentConflict, ErrPatientBlacklisted, ErrAgentCircuitOpen,
		ErrAgentMaxConcurrent, ErrAgentEscalationRequired, ErrInternalServer, ErrRateLimit,
		ErrAgentNotAvailable, ErrAgentOptedOut,
	} {
		statusCodes[ErrorCodeToHTTP(code)] = true
	}

	expected := []int{202, 400, 401, 403, 404, 409, 423, 429, 500, 503}
	for _, s := range expected {
		if !statusCodes[s] {
			t.Errorf("HTTP status %d is not used by any error code", s)
		}
	}
}
