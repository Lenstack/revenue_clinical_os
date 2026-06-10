package auth

import (
	"context"
	"fmt"

	"github.com/gofiber/fiber/v3"
	"github.com/jackc/pgx/v5/pgxpool"
)

// GetClaims extracts JWT claims from the Fiber context.
func GetClaims(c fiber.Ctx) *JWTClaims {
	claims, ok := c.Locals("claims").(*JWTClaims)
	if !ok {
		return nil
	}
	return claims
}

// SetRLSContext sets the RLS session parameters on a database connection.
// Uses SET LOCAL so the context is transaction-scoped.
func SetRLSContext(ctx context.Context, conn *pgxpool.Conn, claims *JWTClaims) error {
	branchID := ""
	if claims.BranchID != nil {
		branchID = *claims.BranchID
	}

	_, err := conn.Exec(ctx, `
		SELECT set_config('app.clinic_id', $1, true),
		       set_config('app.user_id', $2, true),
		       set_config('app.role', $3, true),
		       set_config('app.branch_id', $4, true)
	`, claims.ClinicID, claims.Sub, claims.Role, branchID)
	if err != nil {
		return fmt.Errorf("set RLS context: %w", err)
	}
	return nil
}

// SetAgentRLSContext sets the RLS context for agent-runner connections.
func SetAgentRLSContext(ctx context.Context, conn *pgxpool.Conn, clinicID string, agentName string) error {
	_, err := conn.Exec(ctx, `
		SELECT set_config('app.clinic_id', $1, true),
		       set_config('app.role', 'AGENT', true),
		       set_config('app.agent_name', $2, true)
	`, clinicID, agentName)
	if err != nil {
		return fmt.Errorf("set agent RLS context: %w", err)
	}
	return nil
}

// NewRLSMiddleware creates a Fiber middleware that sets RLS context for each request.
func NewRLSMiddleware(db *pgxpool.Pool) fiber.Handler {
	return func(c fiber.Ctx) error {
		claims := GetClaims(c)
		if claims == nil {
			return c.Next()
		}

		conn, err := db.Acquire(c.Context())
		if err != nil {
			return c.Next()
		}
		defer conn.Release()

		if err := SetRLSContext(c.Context(), conn, claims); err != nil {
			return c.Next()
		}

		return c.Next()
	}
}
