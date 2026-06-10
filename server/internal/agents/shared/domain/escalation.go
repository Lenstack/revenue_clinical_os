package domain

import "time"

// EscalationReason represents the reason for escalating a task to a human.
type EscalationReason string

const (
	EscalationLowConfidence      EscalationReason = "LOW_CONFIDENCE"
	EscalationAmountExceeded     EscalationReason = "AMOUNT_EXCEEDED"
	EscalationMaxRetries         EscalationReason = "MAX_RETRIES"
	EscalationServiceUnavailable EscalationReason = "SERVICE_UNAVAILABLE"
	EscalationEmergency          EscalationReason = "EMERGENCY"
	EscalationDispute            EscalationReason = "DISPUTE"
)

// EscalationInfo represents information about a task that has been escalated.
type EscalationInfo struct {
	Reason      EscalationReason `json:"reason"`
	EscalatedAt time.Time        `json:"escalated_at"`
	EscalatedTo *string          `json:"escalated_to,omitempty"` // UserID who resolved it
	ResolvedAt  *time.Time       `json:"resolved_at,omitempty"`
	HumanAction *string          `json:"human_action,omitempty"`
	HumanNotes  *string          `json:"human_notes,omitempty"`
}

// IsResolved returns true if the escalation has been resolved by a human.
func (e *EscalationInfo) IsResolved() bool {
	return e.ResolvedAt != nil
}

// Resolve marks the escalation as resolved.
func (e *EscalationInfo) Resolve(userID string, action string, notes string) {
	now := time.Now()
	e.EscalatedTo = &userID
	e.ResolvedAt = &now
	e.HumanAction = &action
	e.HumanNotes = &notes
}

// NewEscalationInfo creates a new EscalationInfo.
func NewEscalationInfo(reason EscalationReason, notes string) *EscalationInfo {
	now := time.Now()
	return &EscalationInfo{
		Reason:      reason,
		EscalatedAt: now,
		HumanNotes:  &notes,
	}
}
