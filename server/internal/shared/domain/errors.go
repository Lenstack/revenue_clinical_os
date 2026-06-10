package domain

// Error codes as defined in specification §13.2.
const (
	// Auth errors (AUTH_*)
	ErrAuthInvalidCredentials = "AUTH_001"
	ErrAuthTokenExpired       = "AUTH_002"
	ErrAuthInsufficientPerms  = "AUTH_004"
	ErrAuth2FARequired        = "AUTH_005"
	ErrAuthAccountLocked      = "AUTH_006"

	// Validation errors (VAL_*)
	ErrValidationFailed   = "VAL_001"
	ErrValidationRequired = "VAL_002"

	// Resource errors (RES_*)
	ErrNotFound = "RES_001"
	ErrConflict = "RES_002"

	// Business errors (BUS_*)
	ErrAppointmentConflict = "BUS_001"
	ErrPatientBlacklisted  = "BUS_003"
	ErrInvoicePaid         = "BUS_004"
	ErrInsufficientStock   = "BUS_005"
	ErrSlotAlreadyBooked   = "BUS_007"
	ErrPlanLimitReached    = "BUS_008"

	// Agent errors (AGT_*)
	ErrAgentNotAvailable       = "AGT_001"
	ErrAgentCircuitOpen        = "AGT_002"
	ErrAgentTaskNotFound       = "AGT_003"
	ErrAgentMaxConcurrent      = "AGT_004"
	ErrAgentOptedOut           = "AGT_005"
	ErrAgentEscalationRequired = "AGT_006"

	// System errors (SYS_*)
	ErrInternalServer = "SYS_001"
	ErrRateLimit      = "SYS_003"
)

// ErrorCodeToHTTP maps error codes to their HTTP status codes.
func ErrorCodeToHTTP(code string) int {
	switch code {
	case ErrAuthInvalidCredentials, ErrAuthTokenExpired, ErrAuth2FARequired:
		return 401
	case ErrAuthAccountLocked:
		return 423
	case ErrAuthInsufficientPerms, ErrPatientBlacklisted, ErrPlanLimitReached, ErrAgentOptedOut:
		return 403
	case ErrNotFound, ErrAgentTaskNotFound:
		return 404
	case ErrConflict, ErrAppointmentConflict, ErrInvoicePaid, ErrInsufficientStock, ErrSlotAlreadyBooked:
		return 409
	case ErrRateLimit, ErrAgentMaxConcurrent:
		return 429
	case ErrInternalServer:
		return 500
	case ErrAgentCircuitOpen:
		return 503
	case ErrAgentNotAvailable:
		return 403
	case ErrAgentEscalationRequired:
		return 202
	default:
		return 400
	}
}

// ErrorCodeMessage returns a default message for a given error code.
func ErrorCodeMessage(code string) string {
	messages := map[string]string{
		ErrAuthInvalidCredentials: "Invalid credentials",
		ErrAuthTokenExpired:       "Token has expired",
		ErrAuthInsufficientPerms:  "Insufficient permissions",
		ErrAuth2FARequired:        "Two-factor authentication required",
		ErrAuthAccountLocked:      "Account is locked",
		ErrValidationFailed:       "Validation failed",
		ErrValidationRequired:     "Required field is missing",
		ErrNotFound:               "Resource not found",
		ErrConflict:               "Resource conflict",
		ErrAppointmentConflict:    "Appointment conflict detected",
		ErrPatientBlacklisted:     "Patient is blacklisted",
		ErrInvoicePaid:            "Invoice has already been paid",
		ErrInsufficientStock:      "Insufficient stock",
		ErrSlotAlreadyBooked:      "Slot is already booked",
		ErrPlanLimitReached:       "Plan limit reached",
		ErrAgentNotAvailable:      "Agent not available for this plan",
		ErrAgentCircuitOpen:       "Agent circuit breaker is open",
		ErrAgentTaskNotFound:      "Agent task not found",
		ErrAgentMaxConcurrent:     "Maximum concurrent agent tasks reached",
		ErrAgentOptedOut:          "Patient has opted out of this agent",
		ErrAgentEscalationRequired: "Agent escalation required",
		ErrInternalServer:         "Internal server error",
		ErrRateLimit:              "Rate limit exceeded",
	}
	if msg, ok := messages[code]; ok {
		return msg
	}
	return "Unknown error"
}
