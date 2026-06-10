package domain

import "testing"

func TestAgentName_Constants(t *testing.T) {
	tests := []struct {
		name     AgentName
		expected string
	}{
		{AgentScheduler, "scheduler"},
		{AgentCollector, "collector"},
		{AgentInventory, "inventory"},
		{AgentDiagnostic, "diagnostic"},
		{AgentMarketing, "marketing"},
		{AgentAnalytics, "analytics"},
	}

	for _, tt := range tests {
		t.Run(string(tt.name), func(t *testing.T) {
			if string(tt.name) != tt.expected {
				t.Errorf("expected %s, got %s", tt.expected, string(tt.name))
			}
		})
	}
}

func TestPriority_Values(t *testing.T) {
	tests := []struct {
		priority Priority
		expected string
	}{
		{PriorityLow, "LOW"},
		{PriorityNormal, "NORMAL"},
		{PriorityHigh, "HIGH"},
		{PriorityCritical, "CRITICAL"},
	}

	for _, tt := range tests {
		t.Run(string(tt.priority), func(t *testing.T) {
			if string(tt.priority) != tt.expected {
				t.Errorf("expected %s, got %s", tt.expected, string(tt.priority))
			}
		})
	}
}

func TestAgentTaskStatus_Values(t *testing.T) {
	tests := []struct {
		status   AgentTaskStatus
		expected string
	}{
		{TaskStatusPending, "PENDING"},
		{TaskStatusQueued, "QUEUED"},
		{TaskStatusRunning, "RUNNING"},
		{TaskStatusWaitingHuman, "WAITING_HUMAN"},
		{TaskStatusCompleted, "COMPLETED"},
		{TaskStatusFailed, "FAILED"},
		{TaskStatusCancelled, "CANCELLED"},
	}

	for _, tt := range tests {
		t.Run(string(tt.status), func(t *testing.T) {
			if string(tt.status) != tt.expected {
				t.Errorf("expected %s, got %s", tt.expected, string(tt.status))
			}
		})
	}
}
