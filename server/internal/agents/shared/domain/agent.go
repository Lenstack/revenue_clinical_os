package domain

import "context"

// AgentName is a type-safe identifier for an agent.
type AgentName string

const (
	AgentScheduler  AgentName = "scheduler"
	AgentCollector  AgentName = "collector"
	AgentInventory  AgentName = "inventory"
	AgentDiagnostic AgentName = "diagnostic"
	AgentMarketing  AgentName = "marketing"
	AgentAnalytics  AgentName = "analytics"
)

// TaskType represents the type of task an agent can handle.
type TaskType string

// AgentService is the primary interface that every agent must implement.
type AgentService interface {
	// Name returns the agent's unique name identifier.
	Name() AgentName

	// Version returns the agent's version string.
	Version() string

	// CanHandle returns true if the agent can handle the given task type.
	CanHandle(ctx context.Context, taskType TaskType) bool

	// Enqueue creates a new task for this agent.
	Enqueue(ctx context.Context, cmd EnqueueTaskCommand) (AgentTaskID, error)

	// GetTask retrieves a task by its ID.
	GetTask(ctx context.Context, id AgentTaskID) (*AgentTask, error)

	// Cancel cancels a task with a reason.
	Cancel(ctx context.Context, id AgentTaskID, reason string) error

	// GetMetrics returns aggregate metrics for this agent.
	GetMetrics(ctx context.Context, q MetricsQuery) (AgentMetrics, error)
}

// EnqueueTaskCommand contains all data needed to enqueue a new agent task.
type EnqueueTaskCommand struct {
	ClinicID      string
	AgentName     AgentName
	TaskType      TaskType
	Priority      Priority
	Input         []byte
	CorrelationID string
	ScheduledAt   *int64 // unix timestamp, nil = immediate
	Deadline      *int64 // unix timestamp, nil = no deadline
}

// MetricsQuery defines filtering parameters for agent metrics.
type MetricsQuery struct {
	AgentName AgentName
	ClinicID  string
	Status    AgentTaskStatus
	From      int64 // unix timestamp
	To        int64 // unix timestamp
}

// AgentMetrics contains aggregate metrics for an agent.
type AgentMetrics struct {
	TotalTasks    int     `json:"total_tasks"`
	Completed     int     `json:"completed"`
	Failed        int     `json:"failed"`
	Pending       int     `json:"pending"`
	AvgDurationMs int64   `json:"avg_duration_ms"`
	TotalTokens   int     `json:"total_tokens"`
	TotalCostUSD  float64 `json:"total_cost_usd"`
}
