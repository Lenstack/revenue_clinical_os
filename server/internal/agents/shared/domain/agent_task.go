package domain

import (
	"encoding/json"
	"time"
)

// AgentTaskID is a type-safe identifier for an agent task.
type AgentTaskID string

// AgentTaskStatus represents the status of an agent task.
type AgentTaskStatus string

const (
	TaskStatusPending      AgentTaskStatus = "PENDING"
	TaskStatusQueued       AgentTaskStatus = "QUEUED"
	TaskStatusRunning      AgentTaskStatus = "RUNNING"
	TaskStatusWaitingHuman AgentTaskStatus = "WAITING_HUMAN"
	TaskStatusCompleted    AgentTaskStatus = "COMPLETED"
	TaskStatusFailed       AgentTaskStatus = "FAILED"
	TaskStatusCancelled    AgentTaskStatus = "CANCELLED"
)

// Priority represents the priority level of a task.
type Priority string

const (
	PriorityLow      Priority = "LOW"
	PriorityNormal   Priority = "NORMAL"
	PriorityHigh     Priority = "HIGH"
	PriorityCritical Priority = "CRITICAL"
)

// PlannedAction represents a single action planned by the LLM.
type PlannedAction struct {
	ToolName    ToolName         `json:"tool_name"`
	Input       json.RawMessage `json:"input"`
	Status      string           `json:"status"` // PENDING|SUCCEEDED|FAILED|SKIPPED
	Output      json.RawMessage `json:"output,omitempty"`
	Error       string           `json:"error,omitempty"`
	StartedAt   *int64           `json:"started_at,omitempty"`
	CompletedAt *int64           `json:"completed_at,omitempty"`
}

// AgentAction represents a single action executed by the agent.
type AgentAction struct {
	ToolName   ToolName         `json:"tool_name"`
	Input      json.RawMessage `json:"input"`
	Output     json.RawMessage `json:"output,omitempty"`
	DurationMs int64            `json:"duration_ms"`
	TokensUsed int              `json:"tokens_used"`
	Status     string           `json:"status"`
	Error      string           `json:"error,omitempty"`
}

// Reflection represents an LLM-generated reflection on task execution.
type Reflection struct {
	Content   string `json:"content"`
	CreatedAt int64  `json:"created_at"`
}

// AgentTask is the core domain aggregate for agent task execution.
type AgentTask struct {
	ID             AgentTaskID
	AgentName      AgentName
	ClinicID       string
	TaskType       TaskType
	Status         AgentTaskStatus
	Priority       Priority
	Input          json.RawMessage
	Output         *json.RawMessage
	ExecutionPlan  []PlannedAction
	Actions        []AgentAction
	Reflections    []Reflection
	Memory         *AgentMemory
	EscalationInfo *EscalationInfo
	RetryCount     int
	MaxRetries     int
	Deadline       *time.Time
	CorrelationID  string
	DomainEvents   []DomainEvent
}

// Status transition validation matrix.
var validTransitions = map[AgentTaskStatus]map[AgentTaskStatus]bool{
	TaskStatusPending: {
		TaskStatusQueued:    true,
		TaskStatusRunning:   true, // direct execution
		TaskStatusCancelled: true,
	},
	TaskStatusQueued: {
		TaskStatusRunning:   true,
		TaskStatusCancelled: true,
	},
	TaskStatusRunning: {
		TaskStatusCompleted:    true,
		TaskStatusFailed:       true,
		TaskStatusWaitingHuman: true,
		TaskStatusQueued:       true, // retry
	},
	TaskStatusWaitingHuman: {
		TaskStatusRunning:  true, // human resolves and continues
		TaskStatusFailed:   true,
		TaskStatusCancelled: true,
	},
	TaskStatusCompleted: {}, // terminal
	TaskStatusFailed:    {}, // terminal
	TaskStatusCancelled: {}, // terminal
}

// Start transitions the task to RUNNING status.
func (t *AgentTask) Start() error {
	if err := t.transitionTo(TaskStatusRunning); err != nil {
		return err
	}
	t.RetryCount = 0
	t.addDomainEvent(NewAgentTaskStarted(
		string(t.ID),
		string(t.AgentName),
		string(t.TaskType),
		t.ClinicID,
	))
	return nil
}

// Complete transitions the task to COMPLETED status.
func (t *AgentTask) Complete() error {
	if err := t.transitionTo(TaskStatusCompleted); err != nil {
		return err
	}
	t.addDomainEvent(&AgentTaskCompleted{
		BaseEvent: BaseEvent{
			eventName:   "agent.task.completed",
			occurredAt:  time.Now(),
			aggregateID: string(t.ID),
		},
		TaskID:    string(t.ID),
		AgentName: string(t.AgentName),
		TaskType:  string(t.TaskType),
		ClinicID:  t.ClinicID,
	})
	return nil
}

// Fail transitions the task to FAILED status.
func (t *AgentTask) Fail(err error) error {
	if err2 := t.transitionTo(TaskStatusFailed); err2 != nil {
		return err2
	}
	t.addDomainEvent(&AgentTaskFailed{
		BaseEvent: BaseEvent{
			eventName:   "agent.task.failed",
			occurredAt:  time.Now(),
			aggregateID: string(t.ID),
		},
		TaskID:    string(t.ID),
		AgentName: string(t.AgentName),
		TaskType:  string(t.TaskType),
		ClinicID:  t.ClinicID,
		Error:     err.Error(),
	})
	return nil
}

// WaitForHuman transitions the task to WAITING_HUMAN status.
func (t *AgentTask) WaitForHuman(reason EscalationReason, details string) error {
	if err := t.transitionTo(TaskStatusWaitingHuman); err != nil {
		return err
	}
	now := time.Now()
	t.EscalationInfo = &EscalationInfo{
		Reason:      reason,
		EscalatedAt: now,
		HumanNotes:  &details,
	}
	t.addDomainEvent(&AgentTaskEscalated{
		BaseEvent: BaseEvent{
			eventName:   "agent.task.escalated",
			occurredAt:  time.Now(),
			aggregateID: string(t.ID),
		},
		TaskID:    string(t.ID),
		AgentName: string(t.AgentName),
		ClinicID:  t.ClinicID,
		Reason:    string(reason),
	})
	return nil
}

// Cancel transitions the task to CANCELLED status.
func (t *AgentTask) Cancel(reason string) error {
	if err := t.transitionTo(TaskStatusCancelled); err != nil {
		return err
	}
	t.addDomainEvent(&AgentTaskCancelled{
		BaseEvent: BaseEvent{
			eventName:   "agent.task.cancelled",
			occurredAt:  time.Now(),
			aggregateID: string(t.ID),
		},
		TaskID:   string(t.ID),
		ClinicID: t.ClinicID,
		Reason:   reason,
	})
	return nil
}

// AddAction appends an executed action to the task.
func (t *AgentTask) AddAction(action AgentAction) {
	t.Actions = append(t.Actions, action)
}

// AddReflection appends a reflection to the task.
func (t *AgentTask) AddReflection(reflection Reflection) {
	t.Reflections = append(t.Reflections, reflection)
}

func (t *AgentTask) transitionTo(status AgentTaskStatus) error {
	valid, ok := validTransitions[t.Status]
	if !ok {
		valid = map[AgentTaskStatus]bool{}
	}
	if !valid[status] {
		return NewInvalidTransitionError(t.Status, status)
	}
	t.Status = status
	return nil
}

func (t *AgentTask) addDomainEvent(event DomainEvent) {
	t.DomainEvents = append(t.DomainEvents, event)
}

// NewAgentTask creates a new AgentTask aggregate with PENDING status.
func NewAgentTask(
	id AgentTaskID,
	agentName AgentName,
	clinicID string,
	taskType TaskType,
	priority Priority,
	input json.RawMessage,
	maxRetries int,
	correlationID string,
	deadline *time.Time,
) *AgentTask {
	return &AgentTask{
		ID:            id,
		AgentName:     agentName,
		ClinicID:      clinicID,
		TaskType:      taskType,
		Status:        TaskStatusPending,
		Priority:      priority,
		Input:         input,
		MaxRetries:    maxRetries,
		CorrelationID: correlationID,
		Deadline:      deadline,
		DomainEvents:  make([]DomainEvent, 0),
	}
}
