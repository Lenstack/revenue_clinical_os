package domain

import (
	"encoding/json"
	"testing"
	"time"
)

func TestAgentTask_StatusTransitions(t *testing.T) {
	tests := []struct {
		name      string
		setup     func() *AgentTask
		action    func(*AgentTask) error
		wantStatus AgentTaskStatus
		wantErr   bool
	}{
		{
			name: "PENDING -> QUEUED (via NewAgentTask then transition)",
			setup: func() *AgentTask {
				return NewAgentTask("task-1", AgentScheduler, "clinic-1", "book", PriorityNormal, json.RawMessage(`{}`), 3, "", nil)
			},
			action: func(t *AgentTask) error {
				return t.transitionTo(TaskStatusQueued)
			},
			wantStatus: TaskStatusQueued,
			wantErr:   false,
		},
		{
			name: "PENDING -> RUNNING (via Start)",
			setup: func() *AgentTask {
				task := NewAgentTask("task-2", AgentScheduler, "clinic-1", "book", PriorityNormal, json.RawMessage(`{}`), 3, "", nil)
				_ = task.transitionTo(TaskStatusQueued)
				return task
			},
			action: func(t *AgentTask) error {
				return t.Start()
			},
			wantStatus: TaskStatusRunning,
			wantErr:   false,
		},
		{
			name: "RUNNING -> COMPLETED",
			setup: func() *AgentTask {
				task := NewAgentTask("task-3", AgentScheduler, "clinic-1", "book", PriorityNormal, json.RawMessage(`{}`), 3, "", nil)
				_ = task.transitionTo(TaskStatusQueued)
				_ = task.Start()
				return task
			},
			action: func(t *AgentTask) error {
				return t.Complete()
			},
			wantStatus: TaskStatusCompleted,
			wantErr:   false,
		},
		{
			name: "RUNNING -> FAILED",
			setup: func() *AgentTask {
				task := NewAgentTask("task-4", AgentScheduler, "clinic-1", "book", PriorityNormal, json.RawMessage(`{}`), 3, "", nil)
				_ = task.transitionTo(TaskStatusQueued)
				_ = task.Start()
				return task
			},
			action: func(t *AgentTask) error {
				return t.Fail(assertAnError)
			},
			wantStatus: TaskStatusFailed,
			wantErr:   false,
		},
		{
			name: "RUNNING -> WAITING_HUMAN",
			setup: func() *AgentTask {
				task := NewAgentTask("task-5", AgentScheduler, "clinic-1", "book", PriorityNormal, json.RawMessage(`{}`), 3, "", nil)
				_ = task.transitionTo(TaskStatusQueued)
				_ = task.Start()
				return task
			},
			action: func(t *AgentTask) error {
				return t.WaitForHuman(EscalationMaxRetries, "max retries exceeded")
			},
			wantStatus: TaskStatusWaitingHuman,
			wantErr:   false,
		},
		{
			name: "COMPLETED -> RUNNING (invalid)",
			setup: func() *AgentTask {
				task := NewAgentTask("task-6", AgentScheduler, "clinic-1", "book", PriorityNormal, json.RawMessage(`{}`), 3, "", nil)
				_ = task.transitionTo(TaskStatusQueued)
				_ = task.Start()
				_ = task.Complete()
				return task
			},
			action: func(t *AgentTask) error {
				return t.Start()
			},
			wantStatus: TaskStatusCompleted,
			wantErr:   true,
		},
		{
			name: "FAILED -> RUNNING (invalid)",
			setup: func() *AgentTask {
				task := NewAgentTask("task-7", AgentScheduler, "clinic-1", "book", PriorityNormal, json.RawMessage(`{}`), 3, "", nil)
				_ = task.transitionTo(TaskStatusQueued)
				_ = task.Start()
				_ = task.Fail(assertAnError)
				return task
			},
			action: func(t *AgentTask) error {
				return t.Start()
			},
			wantStatus: TaskStatusFailed,
			wantErr:   true,
		},
		{
			name: "PENDING -> CANCELLED",
			setup: func() *AgentTask {
				return NewAgentTask("task-8", AgentScheduler, "clinic-1", "book", PriorityNormal, json.RawMessage(`{}`), 3, "", nil)
			},
			action: func(t *AgentTask) error {
				return t.Cancel("no longer needed")
			},
			wantStatus: TaskStatusCancelled,
			wantErr:   false,
		},
		{
			name: "RUNNING -> QUEUED (retry)",
			setup: func() *AgentTask {
				task := NewAgentTask("task-9", AgentScheduler, "clinic-1", "book", PriorityNormal, json.RawMessage(`{}`), 3, "", nil)
				_ = task.transitionTo(TaskStatusQueued)
				_ = task.Start()
				return task
			},
			action: func(t *AgentTask) error {
				return t.transitionTo(TaskStatusQueued)
			},
			wantStatus: TaskStatusQueued,
			wantErr:   false,
		},
		{
			name: "WAITING_HUMAN -> CANCELLED",
			setup: func() *AgentTask {
				task := NewAgentTask("task-10", AgentScheduler, "clinic-1", "book", PriorityNormal, json.RawMessage(`{}`), 3, "", nil)
				_ = task.transitionTo(TaskStatusQueued)
				_ = task.Start()
				_ = task.WaitForHuman(EscalationMaxRetries, "needs review")
				return task
			},
			action: func(t *AgentTask) error {
				return t.Cancel("human declined")
			},
			wantStatus: TaskStatusCancelled,
			wantErr:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			task := tt.setup()
			err := tt.action(task)

			if (err != nil) != tt.wantErr {
				t.Errorf("action error = %v, wantErr = %v", err, tt.wantErr)
			}
			if task.Status != tt.wantStatus {
				t.Errorf("status = %v, want %v", task.Status, tt.wantStatus)
			}
		})
	}
}

func TestAgentTask_DomainEvents(t *testing.T) {
	t.Run("Start emits AgentTaskStarted event", func(t *testing.T) {
		task := NewAgentTask("task-ev-1", AgentScheduler, "clinic-1", "book", PriorityNormal, json.RawMessage(`{}`), 3, "", nil)
		_ = task.transitionTo(TaskStatusQueued)

		_ = task.Start()

		found := false
		for _, ev := range task.DomainEvents {
			if ev.EventName() == "agent.task.started" {
				found = true
				break
			}
		}
		if !found {
			t.Error("expected AgentTaskStarted domain event, not found")
		}
	})

	t.Run("Complete emits AgentTaskCompleted event", func(t *testing.T) {
		task := NewAgentTask("task-ev-2", AgentScheduler, "clinic-1", "book", PriorityNormal, json.RawMessage(`{}`), 3, "", nil)
		_ = task.transitionTo(TaskStatusQueued)
		_ = task.Start()

		_ = task.Complete()

		found := false
		for _, ev := range task.DomainEvents {
			if ev.EventName() == "agent.task.completed" {
				found = true
				break
			}
		}
		if !found {
			t.Error("expected AgentTaskCompleted domain event, not found")
		}
	})

	t.Run("Fail emits AgentTaskFailed event", func(t *testing.T) {
		task := NewAgentTask("task-ev-3", AgentScheduler, "clinic-1", "book", PriorityNormal, json.RawMessage(`{}`), 3, "", nil)
		_ = task.transitionTo(TaskStatusQueued)
		_ = task.Start()

		_ = task.Fail(assertAnError)

		found := false
		for _, ev := range task.DomainEvents {
			if ev.EventName() == "agent.task.failed" {
				found = true
				break
			}
		}
		if !found {
			t.Error("expected AgentTaskFailed domain event, not found")
		}
	})

	t.Run("WaitForHuman emits AgentTaskEscalated event", func(t *testing.T) {
		task := NewAgentTask("task-ev-4", AgentScheduler, "clinic-1", "book", PriorityNormal, json.RawMessage(`{}`), 3, "", nil)
		_ = task.transitionTo(TaskStatusQueued)
		_ = task.Start()

		_ = task.WaitForHuman(EscalationMaxRetries, "needs review")

		found := false
		for _, ev := range task.DomainEvents {
			if ev.EventName() == "agent.task.escalated" {
				found = true
				break
			}
		}
		if !found {
			t.Error("expected AgentTaskEscalated domain event, not found")
		}
	})

	t.Run("Cancel emits AgentTaskCancelled event", func(t *testing.T) {
		task := NewAgentTask("task-ev-5", AgentScheduler, "clinic-1", "book", PriorityNormal, json.RawMessage(`{}`), 3, "", nil)
		_ = task.Cancel("cancelled")

		found := false
		for _, ev := range task.DomainEvents {
			if ev.EventName() == "agent.task.cancelled" {
				found = true
				break
			}
		}
		if !found {
			t.Error("expected AgentTaskCancelled domain event, not found")
		}
	})
}

func TestAgentTask_AddAction(t *testing.T) {
	task := NewAgentTask("task-act-1", AgentScheduler, "clinic-1", "book", PriorityNormal, json.RawMessage(`{}`), 3, "", nil)

	action := AgentAction{
		ToolName:   "get_slots",
		Input:      json.RawMessage(`{"date":"2026-06-10"}`),
		Output:     json.RawMessage(`{"slots":["09:00","10:00"]}`),
		DurationMs: 150,
		Status:     "SUCCEEDED",
	}
	task.AddAction(action)

	if len(task.Actions) != 1 {
		t.Errorf("expected 1 action, got %d", len(task.Actions))
	}
	if task.Actions[0].ToolName != "get_slots" {
		t.Errorf("expected tool name 'get_slots', got %s", task.Actions[0].ToolName)
	}
}

func TestAgentTask_AddReflection(t *testing.T) {
	task := NewAgentTask("task-ref-1", AgentScheduler, "clinic-1", "book", PriorityNormal, json.RawMessage(`{}`), 3, "", nil)

	reflection := Reflection{
		Content:   "The booking went smoothly",
		CreatedAt: time.Now().Unix(),
	}
	task.AddReflection(reflection)

	if len(task.Reflections) != 1 {
		t.Errorf("expected 1 reflection, got %d", len(task.Reflections))
	}
	if task.Reflections[0].Content != "The booking went smoothly" {
		t.Errorf("unexpected reflection content: %s", task.Reflections[0].Content)
	}
}

func TestInvalidTransitionError(t *testing.T) {
	err := NewInvalidTransitionError(TaskStatusCompleted, TaskStatusRunning)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	expected := "invalid status transition from COMPLETED to RUNNING"
	if err.Error() != expected {
		t.Errorf("expected %q, got %q", expected, err.Error())
	}
}

// assertAnError is a sentinel error for testing failure transitions.
var assertAnError = &testError{"something went wrong"}

type testError struct{ msg string }

func (e *testError) Error() string { return e.msg }
