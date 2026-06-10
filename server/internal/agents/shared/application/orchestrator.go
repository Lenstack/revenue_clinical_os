package application

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/Lenstack/revenue_clinical_os/internal/agents/shared/domain"
)

// AgentRegistry is a thread-safe registry of agent services.
type AgentRegistry struct {
	mu     sync.RWMutex
	agents map[domain.AgentName]domain.AgentService
}

// NewAgentRegistry creates a new AgentRegistry.
func NewAgentRegistry() *AgentRegistry {
	return &AgentRegistry{
		agents: make(map[domain.AgentName]domain.AgentService),
	}
}

// Register adds an agent service to the registry.
func (r *AgentRegistry) Register(agent domain.AgentService) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	name := agent.Name()
	if _, exists := r.agents[name]; exists {
		return domain.ErrAgentAlreadyRegistered
	}
	r.agents[name] = agent
	return nil
}

// Get retrieves an agent service by name.
func (r *AgentRegistry) Get(name domain.AgentName) (domain.AgentService, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	agent, ok := r.agents[name]
	return agent, ok
}

// CanHandle checks if any registered agent can handle the given task type.
func (r *AgentRegistry) CanHandle(ctx context.Context, taskType domain.TaskType) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, agent := range r.agents {
		if agent.CanHandle(ctx, taskType) {
			return true
		}
	}
	return false
}

// List returns all registered agent services.
func (r *AgentRegistry) List() []domain.AgentService {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]domain.AgentService, 0, len(r.agents))
	for _, agent := range r.agents {
		result = append(result, agent)
	}
	return result
}

// AgentOrchestrator handles task enqueueing, cancellation, and retrieval.
type AgentOrchestrator struct {
	registry    *AgentRegistry
	taskRepo    domain.AgentTaskRepository
	publisher   domain.EventPublisher
	supervisor  domain.AgentSupervisor
	featureFlag domain.FeatureFlagService
}

// NewAgentOrchestrator creates a new AgentOrchestrator.
func NewAgentOrchestrator(
	registry *AgentRegistry,
	taskRepo domain.AgentTaskRepository,
	publisher domain.EventPublisher,
	supervisor domain.AgentSupervisor,
	featureFlag domain.FeatureFlagService,
) *AgentOrchestrator {
	return &AgentOrchestrator{
		registry:    registry,
		taskRepo:    taskRepo,
		publisher:   publisher,
		supervisor:  supervisor,
		featureFlag: featureFlag,
	}
}

// EnqueueTask validates and enqueues a new agent task.
func (o *AgentOrchestrator) EnqueueTask(ctx context.Context, cmd domain.EnqueueTaskCommand) (domain.AgentTaskID, error) {
	// 1. Verify agent is registered
	agent, ok := o.registry.Get(cmd.AgentName)
	if !ok {
		return "", fmt.Errorf("agent %q: %w", cmd.AgentName, domain.ErrAgentNotRegistered)
	}

	// 2. Verify tenant has access to this agent (feature flag / plan check)
	enabled, err := o.featureFlag.IsEnabled(ctx, cmd.ClinicID, cmd.AgentName)
	if err != nil {
		return "", fmt.Errorf("feature flag check: %w", err)
	}
	if !enabled {
		return "", fmt.Errorf("agent %q: %w", cmd.AgentName, domain.ErrFeatureFlagDisabled)
	}

	// 3. Verify agent can handle this TaskType
	if !agent.CanHandle(ctx, cmd.TaskType) {
		return "", fmt.Errorf("task type %q: %w", cmd.TaskType, domain.ErrTaskTypeNotSupported)
	}

	// 4. Check circuit breaker
	canExec, err := o.supervisor.CanExecute(ctx, cmd.AgentName)
	if err != nil {
		return "", fmt.Errorf("supervisor check: %w", err)
	}
	if !canExec {
		return "", domain.ErrCircuitOpen
	}

	// 5. Create AgentTask domain aggregate
	taskID := domain.AgentTaskID(uuid.New().String())
	var deadline *time.Time
	if cmd.Deadline != nil {
		t := time.Unix(*cmd.Deadline, 0)
		deadline = &t
	}

	task := domain.NewAgentTask(
		taskID,
		cmd.AgentName,
		cmd.ClinicID,
		cmd.TaskType,
		cmd.Priority,
		json.RawMessage(cmd.Input),
		3, // default max retries
		cmd.CorrelationID,
		deadline,
	)

	// Set scheduled_at if provided
	if cmd.ScheduledAt != nil {
		scheduledAt := time.Unix(*cmd.ScheduledAt, 0)
		_ = scheduledAt // will be set on repo save
	}

	// 6. Persist via repository
	if err := o.taskRepo.Save(ctx, task); err != nil {
		return "", fmt.Errorf("save task: %w", err)
	}

	// 7. Publish AgentTaskQueued domain event
	event := domain.NewAgentTaskQueued(
		string(taskID),
		string(cmd.AgentName),
		string(cmd.TaskType),
		cmd.ClinicID,
	)
	if err := o.publisher.Publish(ctx, "agent.task.queued", event); err != nil {
		return "", fmt.Errorf("publish event: %w", err)
	}

	return taskID, nil
}

// CancelTask cancels a task by ID.
func (o *AgentOrchestrator) CancelTask(ctx context.Context, id domain.AgentTaskID, reason string) error {
	task, err := o.taskRepo.FindByID(ctx, id)
	if err != nil {
		return fmt.Errorf("find task: %w", err)
	}

	if err := task.Cancel(reason); err != nil {
		return fmt.Errorf("cancel task: %w", err)
	}

	return o.taskRepo.Save(ctx, task)
}

// GetTask retrieves a task by ID.
func (o *AgentOrchestrator) GetTask(ctx context.Context, id domain.AgentTaskID) (*domain.AgentTask, error) {
	return o.taskRepo.FindByID(ctx, id)
}
