package testhelpers

import (
	"encoding/json"
	"time"

	"github.com/Lenstack/revenue_clinical_os/internal/agents/shared/domain"
)

// AgentTaskBuilder is a fluent builder for creating AgentTask test fixtures.
type AgentTaskBuilder struct {
	task *domain.AgentTask
}

// NewAgentTaskBuilder creates a new AgentTaskBuilder with default values.
func NewAgentTaskBuilder() *AgentTaskBuilder {
	return &AgentTaskBuilder{
		task: &domain.AgentTask{
			ID:           domain.AgentTaskID("test-task-id"),
			AgentName:    domain.AgentScheduler,
			ClinicID:     "clinic-1",
			TaskType:     "book_appointment",
			Status:       domain.TaskStatusPending,
			Priority:     domain.PriorityNormal,
			Input:        json.RawMessage(`{}`),
			MaxRetries:   3,
			DomainEvents: make([]domain.DomainEvent, 0),
		},
	}
}

// WithID sets the task ID.
func (b *AgentTaskBuilder) WithID(id domain.AgentTaskID) *AgentTaskBuilder {
	b.task.ID = id
	return b
}

// WithAgentName sets the agent name.
func (b *AgentTaskBuilder) WithAgentName(name domain.AgentName) *AgentTaskBuilder {
	b.task.AgentName = name
	return b
}

// WithClinicID sets the clinic ID.
func (b *AgentTaskBuilder) WithClinicID(id string) *AgentTaskBuilder {
	b.task.ClinicID = id
	return b
}

// WithStatus sets the task status.
func (b *AgentTaskBuilder) WithStatus(s domain.AgentTaskStatus) *AgentTaskBuilder {
	b.task.Status = s
	return b
}

// WithTaskType sets the task type.
func (b *AgentTaskBuilder) WithTaskType(t domain.TaskType) *AgentTaskBuilder {
	b.task.TaskType = t
	return b
}

// WithPriority sets the priority.
func (b *AgentTaskBuilder) WithPriority(p domain.Priority) *AgentTaskBuilder {
	b.task.Priority = p
	return b
}

// WithInput sets the task input.
func (b *AgentTaskBuilder) WithInput(input json.RawMessage) *AgentTaskBuilder {
	b.task.Input = input
	return b
}

// WithOutput sets the task output.
func (b *AgentTaskBuilder) WithOutput(output json.RawMessage) *AgentTaskBuilder {
	b.task.Output = &output
	return b
}

// WithRetryCount sets the retry count.
func (b *AgentTaskBuilder) WithRetryCount(count int) *AgentTaskBuilder {
	b.task.RetryCount = count
	return b
}

// WithMaxRetries sets the max retries.
func (b *AgentTaskBuilder) WithMaxRetries(max int) *AgentTaskBuilder {
	b.task.MaxRetries = max
	return b
}

// WithCorrelationID sets the correlation ID.
func (b *AgentTaskBuilder) WithCorrelationID(id string) *AgentTaskBuilder {
	b.task.CorrelationID = id
	return b
}

// WithDeadline sets the deadline.
func (b *AgentTaskBuilder) WithDeadline(t time.Time) *AgentTaskBuilder {
	b.task.Deadline = &t
	return b
}

// WithActions sets the actions.
func (b *AgentTaskBuilder) WithActions(actions []domain.AgentAction) *AgentTaskBuilder {
	b.task.Actions = actions
	return b
}

// WithReflections sets the reflections.
func (b *AgentTaskBuilder) WithReflections(reflections []domain.Reflection) *AgentTaskBuilder {
	b.task.Reflections = reflections
	return b
}

// Pending sets the task as PENDING (default).
func (b *AgentTaskBuilder) Pending() *AgentTaskBuilder {
	b.task.Status = domain.TaskStatusPending
	return b
}

// Running sets the task as RUNNING.
func (b *AgentTaskBuilder) Running() *AgentTaskBuilder {
	b.task.Status = domain.TaskStatusRunning
	return b
}

// Completed sets the task as COMPLETED.
func (b *AgentTaskBuilder) Completed() *AgentTaskBuilder {
	b.task.Status = domain.TaskStatusCompleted
	return b
}

// Failed sets the task as FAILED.
func (b *AgentTaskBuilder) Failed() *AgentTaskBuilder {
	b.task.Status = domain.TaskStatusFailed
	return b
}

// WaitingHuman sets the task as WAITING_HUMAN.
func (b *AgentTaskBuilder) WaitingHuman() *AgentTaskBuilder {
	b.task.Status = domain.TaskStatusWaitingHuman
	return b
}

// Build returns the constructed AgentTask.
func (b *AgentTaskBuilder) Build() *domain.AgentTask {
	return b.task
}
