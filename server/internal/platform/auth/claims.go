package auth

import "time"

// JWTClaims represents the claims in a DentalOS JWE token.
// As defined in specification §12.1.
type JWTClaims struct {
	Sub              string   `json:"sub"`                        // user_id
	Iss              string   `json:"iss"`                        // "dentalos"
	Aud              []string `json:"aud"`                        // ["api"]
	Exp              int64    `json:"exp"`                        // expiration timestamp
	Iat              int64    `json:"iat"`                        // issued at timestamp
	Jti              string   `json:"jti"`                        // unique token ID (for revocation)
	ClinicID         string   `json:"clinic_id"`                  // tenant clinic ID
	BranchID         *string  `json:"branch_id,omitempty"`        // branch ID (optional)
	Role             string   `json:"role"`                       // user role
	Permissions      []string `json:"perms"`                      // permission strings
	TenantPlan       string   `json:"plan"`                       // tenant subscription plan
	SessionID        string   `json:"session_id"`                 // session identifier
	AgentPermissions []string `json:"agent_perms,omitempty"`      // agent permissions
}

// Valid implements jwt.Claims interface for standard validation.
func (c JWTClaims) Valid() error {
	now := time.Now().Unix()
	if c.Exp > 0 && now > c.Exp {
		return ErrTokenExpired
	}
	if c.Iat > 0 && now < c.Iat {
		return ErrTokenNotYetValid
	}
	return nil
}

// IsExpired checks if the token is expired.
func (c JWTClaims) IsExpired() bool {
	return time.Now().Unix() > c.Exp
}

// HasPermission checks if the claims have a specific permission.
func (c JWTClaims) HasPermission(permission string) bool {
	for _, p := range c.Permissions {
		if p == "*:*" || p == permission {
			return true
		}
	}
	return false
}

// HasAgentPermission checks if the claims have a specific agent permission.
func (c JWTClaims) HasAgentPermission(permission string) bool {
	for _, p := range c.AgentPermissions {
		if p == "*:*" || p == permission {
			return true
		}
	}
	return false
}
