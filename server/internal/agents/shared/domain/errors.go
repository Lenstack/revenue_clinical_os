package domain

import "fmt"

// InvalidTransitionError is returned when an invalid status transition is attempted.
type InvalidTransitionError struct {
	Current AgentTaskStatus
	Target  AgentTaskStatus
}

func (e *InvalidTransitionError) Error() string {
	return fmt.Sprintf("invalid status transition from %s to %s", e.Current, e.Target)
}

// NewInvalidTransitionError creates a new InvalidTransitionError.
func NewInvalidTransitionError(current, target AgentTaskStatus) *InvalidTransitionError {
	return &InvalidTransitionError{Current: current, Target: target}
}

// ErrTaskNotFound is returned when a task is not found.
var ErrTaskNotFound = fmt.Errorf("agent task not found")

// ErrAgentNotRegistered is returned when an agent is not registered.
var ErrAgentNotRegistered = fmt.Errorf("agent not registered")

// ErrToolNotFound is returned when a tool is not found in the registry.
var ErrToolNotFound = fmt.Errorf("tool not found")

// ErrToolAlreadyRegistered is returned when trying to register a duplicate tool.
var ErrToolAlreadyRegistered = fmt.Errorf("tool already registered")

// ErrAgentAlreadyRegistered is returned when trying to register a duplicate agent.
var ErrAgentAlreadyRegistered = fmt.Errorf("agent already registered")

// ErrNoResponseConfigured is returned when a mock has no matching response configured.
var ErrNoResponseConfigured = fmt.Errorf("no response configured for the given input")

// ErrCircuitOpen is returned when the circuit breaker is open.
var ErrCircuitOpen = fmt.Errorf("circuit breaker is open")

// ErrFeatureFlagDisabled is returned when a feature flag is disabled.
var ErrFeatureFlagDisabled = fmt.Errorf("feature flag disabled for this tenant")

// ErrTaskTypeNotSupported is returned when an agent cannot handle the task type.
var ErrTaskTypeNotSupported = fmt.Errorf("task type not supported by this agent")
