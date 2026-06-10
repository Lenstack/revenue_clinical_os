package auth

import (
	"encoding/json"
)

// MarshalJSON implements json.Marshaler for JWTClaims.
func (c JWTClaims) MarshalJSON() ([]byte, error) {
	type Alias JWTClaims
	return json.Marshal(struct {
		Alias
	}{
		Alias: Alias(c),
	})
}

// UnmarshalJSON implements json.Unmarshaler for JWTClaims.
func (c *JWTClaims) UnmarshalJSON(data []byte) error {
	type Alias JWTClaims
	aux := &struct {
		*Alias
	}{
		Alias: (*Alias)(c),
	}
	if err := json.Unmarshal(data, aux); err != nil {
		return err
	}
	return nil
}
