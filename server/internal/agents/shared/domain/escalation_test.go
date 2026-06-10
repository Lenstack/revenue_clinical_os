package domain

import (
	"testing"
	"time"
)

func TestEscalationInfo_Create(t *testing.T) {
	info := NewEscalationInfo(EscalationMaxRetries, "max retries exceeded")

	if info.Reason != EscalationMaxRetries {
		t.Errorf("expected reason MAX_RETRIES, got %s", info.Reason)
	}
	if info.EscalatedAt.IsZero() {
		t.Error("expected EscalatedAt to be set")
	}
	if info.IsResolved() {
		t.Error("expected escalation to not be resolved initially")
	}
	if info.HumanNotes == nil || *info.HumanNotes != "max retries exceeded" {
		t.Errorf("unexpected notes: %v", info.HumanNotes)
	}
}

func TestEscalationInfo_Resolve(t *testing.T) {
	info := NewEscalationInfo(EscalationLowConfidence, "low confidence on intent")

	userID := "user-123"
	action := "APPROVED_AND_CONTINUED"
	notes := "Reviewed and approved booking"

	info.Resolve(userID, action, notes)

	if !info.IsResolved() {
		t.Error("expected escalation to be resolved")
	}
	if info.ResolvedAt == nil || info.ResolvedAt.IsZero() {
		t.Error("expected ResolvedAt to be set")
	}
	if info.EscalatedTo == nil || *info.EscalatedTo != "user-123" {
		t.Errorf("unexpected escalated_to: %v", info.EscalatedTo)
	}
	if info.HumanAction == nil || *info.HumanAction != "APPROVED_AND_CONTINUED" {
		t.Errorf("unexpected human_action: %v", info.HumanAction)
	}
}

func TestEscalationInfo_AllReasons(t *testing.T) {
	reasons := []struct {
		reason EscalationReason
		expect string
	}{
		{EscalationLowConfidence, "LOW_CONFIDENCE"},
		{EscalationAmountExceeded, "AMOUNT_EXCEEDED"},
		{EscalationMaxRetries, "MAX_RETRIES"},
		{EscalationServiceUnavailable, "SERVICE_UNAVAILABLE"},
		{EscalationEmergency, "EMERGENCY"},
		{EscalationDispute, "DISPUTE"},
	}

	for _, r := range reasons {
		t.Run(string(r.reason), func(t *testing.T) {
			if string(r.reason) != r.expect {
				t.Errorf("expected %s, got %s", r.expect, string(r.reason))
			}
		})
	}
}

func TestEscalationInfo_IsResolved(t *testing.T) {
	info := NewEscalationInfo(EscalationEmergency, "emergency detected")
	if info.IsResolved() {
		t.Error("new escalation should not be resolved")
	}

	info.Resolve("user-1", "ESCALATED", "handled")
	if !info.IsResolved() {
		t.Error("resolved escalation should be resolved")
	}
}

func TestEscalationInfo_DefaultTimeValues(t *testing.T) {
	info := NewEscalationInfo(EscalationDispute, "patient disputing charge")

	// EscalatedAt should be close to now
	now := time.Now()
	if info.EscalatedAt.After(now) {
		t.Error("EscalatedAt should not be in the future")
	}
	if now.Sub(info.EscalatedAt) > time.Second {
		t.Error("EscalatedAt should be very recent")
	}
}
