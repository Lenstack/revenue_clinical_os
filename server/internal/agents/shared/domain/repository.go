package domain

import (
	"context"
	"encoding/json"
)

// AgentTaskRepository defines the persistence contract for agent tasks.
type AgentTaskRepository interface {
	// Save persists a new or updated agent task.
	Save(ctx context.Context, task *AgentTask) error

	// FindByID retrieves a task by its ID.
	FindByID(ctx context.Context, id AgentTaskID) (*AgentTask, error)

	// FindPending retrieves pending/queued tasks for a specific agent.
	FindPending(ctx context.Context, agentName AgentName, limit int) ([]*AgentTask, error)

	// UpdateStatus updates only the status and optional output of a task.
	UpdateStatus(ctx context.Context, id AgentTaskID, status AgentTaskStatus, output json.RawMessage) error
}

// AgentMemoryRepository defines the persistence contract for agent memory.
type AgentMemoryRepository interface {
	// Find retrieves the memory for a given agent, clinic, and subject.
	Find(ctx context.Context, agentName AgentName, clinicID string, subjectID string, subjectType string) (*AgentMemory, error)

	// Save persists a new or updated agent memory.
	Save(ctx context.Context, memory *AgentMemory) error

	// SearchSimilar searches for similar memory entries by embedding.
	SearchSimilar(ctx context.Context, agentName AgentName, clinicID string, embedding []float32, limit int) ([]MemoryEntry, error)
}

// EventPublisher defines the contract for publishing domain events.
type EventPublisher interface {
	// Publish publishes an event to the message bus.
	Publish(ctx context.Context, topic string, payload interface{}) error
}

// FeatureFlagService defines the contract for checking feature flags.
type FeatureFlagService interface {
	// IsEnabled checks if a feature is enabled for a given clinic and agent.
	IsEnabled(ctx context.Context, clinicID string, agentName AgentName) (bool, error)
}

// AgentSupervisor defines the contract for the supervisor that manages circuit breakers and retries.
type AgentSupervisor interface {
	// CanExecute checks if the agent can execute tasks (circuit breaker check).
	CanExecute(ctx context.Context, agentName AgentName) (bool, error)

	// RecordSuccess records a successful execution.
	RecordSuccess(ctx context.Context, agentName AgentName)

	// RecordFailure records a failed execution.
	RecordFailure(ctx context.Context, agentName AgentName)

	// GetRetryPolicy returns the retry policy for an agent.
	GetRetryPolicy(agentName AgentName) RetryPolicy

	// ShouldRetry determines if a task should be retried.
	ShouldRetry(task *AgentTask) bool

	// NextRetryInterval calculates the next retry interval.
	NextRetryInterval(task *AgentTask) RetryInterval
}

// RetryPolicy defines the parameters for retrying failed tasks.
type RetryPolicy struct {
	MaxRetries       int
	InitialInterval  int64 // milliseconds
	Multiplier       float64
	MaxInterval      int64 // milliseconds, 0 = no cap
}

// RetryInterval contains the calculated retry information.
type RetryInterval struct {
	Interval int64 // milliseconds
	Attempt  int
}
