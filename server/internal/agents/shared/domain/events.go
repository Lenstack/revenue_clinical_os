package domain

import "time"

// DomainEvent is the interface that all domain events must implement.
type DomainEvent interface {
	EventName() string
	OccurredAt() time.Time
	AggregateID() string
}

// BaseEvent provides common fields for all domain events.
type BaseEvent struct {
	eventName   string
	occurredAt  time.Time
	aggregateID string
}

func (e BaseEvent) EventName() string   { return e.eventName }
func (e BaseEvent) OccurredAt() time.Time { return e.occurredAt }
func (e BaseEvent) AggregateID() string   { return e.aggregateID }

// AgentTaskQueued is emitted when a task is successfully enqueued.
type AgentTaskQueued struct {
	BaseEvent
	TaskID    string `json:"task_id"`
	AgentName string `json:"agent_name"`
	TaskType  string `json:"task_type"`
	ClinicID  string `json:"clinic_id"`
}

// AgentTaskStarted is emitted when a task begins execution.
type AgentTaskStarted struct {
	BaseEvent
	TaskID    string `json:"task_id"`
	AgentName string `json:"agent_name"`
	TaskType  string `json:"task_type"`
	ClinicID  string `json:"clinic_id"`
}

// AgentTaskCompleted is emitted when a task completes successfully.
type AgentTaskCompleted struct {
	BaseEvent
	TaskID    string `json:"task_id"`
	AgentName string `json:"agent_name"`
	TaskType  string `json:"task_type"`
	ClinicID  string `json:"clinic_id"`
}

// AgentTaskFailed is emitted when a task fails.
type AgentTaskFailed struct {
	BaseEvent
	TaskID    string `json:"task_id"`
	AgentName string `json:"agent_name"`
	TaskType  string `json:"task_type"`
	ClinicID  string `json:"clinic_id"`
	Error     string `json:"error"`
}

// AgentTaskEscalated is emitted when a task is escalated to a human.
type AgentTaskEscalated struct {
	BaseEvent
	TaskID    string `json:"task_id"`
	AgentName string `json:"agent_name"`
	ClinicID  string `json:"clinic_id"`
	Reason    string `json:"reason"`
}

// AgentTaskCancelled is emitted when a task is cancelled.
type AgentTaskCancelled struct {
	BaseEvent
	TaskID   string `json:"task_id"`
	ClinicID string `json:"clinic_id"`
	Reason   string `json:"reason"`
}

// NewAgentTaskQueued creates a new AgentTaskQueued event.
func NewAgentTaskQueued(taskID, agentName, taskType, clinicID string) *AgentTaskQueued {
	return &AgentTaskQueued{
		BaseEvent: BaseEvent{
			eventName:   "agent.task.queued",
			occurredAt:  time.Now(),
			aggregateID: taskID,
		},
		TaskID:    taskID,
		AgentName: agentName,
		TaskType:  taskType,
		ClinicID:  clinicID,
	}
}

// NewAgentTaskStarted creates a new AgentTaskStarted event.
func NewAgentTaskStarted(taskID, agentName, taskType, clinicID string) *AgentTaskStarted {
	return &AgentTaskStarted{
		BaseEvent: BaseEvent{
			eventName:   "agent.task.started",
			occurredAt:  time.Now(),
			aggregateID: taskID,
		},
		TaskID:    taskID,
		AgentName: agentName,
		TaskType:  taskType,
		ClinicID:  clinicID,
	}
}
