package application

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/Lenstack/revenue_clinical_os/internal/agents/shared/domain"
)

func TestAgentRegistry_RegisterAndGet(t *testing.T) {
	reg := NewAgentRegistry()

	agent := &mockAgentService{name: domain.AgentScheduler, taskType: "book"}
	err := reg.Register(agent)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	got, ok := reg.Get(domain.AgentScheduler)
	if !ok {
		t.Fatal("expected to find agent")
	}
	if got.Name() != domain.AgentScheduler {
		t.Errorf("expected scheduler, got %s", got.Name())
	}
}

func TestAgentRegistry_RegisterDuplicate(t *testing.T) {
	reg := NewAgentRegistry()

	_ = reg.Register(&mockAgentService{name: domain.AgentScheduler})
	err := reg.Register(&mockAgentService{name: domain.AgentScheduler})
	if err == nil {
		t.Fatal("expected error for duplicate registration")
	}
	if !errors.Is(err, domain.ErrAgentAlreadyRegistered) {
		t.Errorf("expected ErrAgentAlreadyRegistered, got %v", err)
	}
}

func TestAgentRegistry_CanHandle(t *testing.T) {
	reg := NewAgentRegistry()
	_ = reg.Register(&mockAgentService{name: domain.AgentScheduler, taskType: "book"})

	if !reg.CanHandle(context.Background(), "book") {
		t.Error("expected CanHandle to return true for 'book'")
	}
	if reg.CanHandle(context.Background(), "send_email") {
		t.Error("expected CanHandle to return false for unknown task type")
	}
}

func TestAgentRegistry_List(t *testing.T) {
	reg := NewAgentRegistry()
	_ = reg.Register(&mockAgentService{name: domain.AgentScheduler})
	_ = reg.Register(&mockAgentService{name: domain.AgentCollector})

	agents := reg.List()
	if len(agents) != 2 {
		t.Errorf("expected 2 agents, got %d", len(agents))
	}
}

func TestOrchestrator_EnqueueTask_Success(t *testing.T) {
	reg := NewAgentRegistry()
	_ = reg.Register(&mockAgentService{name: domain.AgentScheduler, taskType: "book"})

	orchestrator := NewAgentOrchestrator(
		reg,
		&mockTaskRepo{},
		&mockPublisher{},
		&mockSupervisor{allowExecution: true},
		&mockFeatureFlag{enabled: true},
	)

	cmd := domain.EnqueueTaskCommand{
		ClinicID:  "clinic-1",
		AgentName: domain.AgentScheduler,
		TaskType:  "book",
		Priority:  domain.PriorityNormal,
		Input:     []byte(`{"date":"2026-06-10"}`),
	}

	id, err := orchestrator.EnqueueTask(context.Background(), cmd)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if id == "" {
		t.Fatal("expected non-empty task ID")
	}
}

func TestOrchestrator_EnqueueTask_AgentNotRegistered(t *testing.T) {
	reg := NewAgentRegistry()
	orchestrator := NewAgentOrchestrator(
		reg,
		&mockTaskRepo{},
		&mockPublisher{},
		&mockSupervisor{allowExecution: true},
		&mockFeatureFlag{enabled: true},
	)

	cmd := domain.EnqueueTaskCommand{
		ClinicID:  "clinic-1",
		AgentName: "nonexistent",
		TaskType:  "book",
		Priority:  domain.PriorityNormal,
		Input:     []byte(`{}`),
	}

	_, err := orchestrator.EnqueueTask(context.Background(), cmd)
	if err == nil {
		t.Fatal("expected error for unregistered agent")
	}
}

func TestOrchestrator_EnqueueTask_FeatureFlagDisabled(t *testing.T) {
	reg := NewAgentRegistry()
	_ = reg.Register(&mockAgentService{name: domain.AgentScheduler, taskType: "book"})

	orchestrator := NewAgentOrchestrator(
		reg,
		&mockTaskRepo{},
		&mockPublisher{},
		&mockSupervisor{allowExecution: true},
		&mockFeatureFlag{enabled: false},
	)

	cmd := domain.EnqueueTaskCommand{
		ClinicID:  "clinic-1",
		AgentName: domain.AgentScheduler,
		TaskType:  "book",
		Priority:  domain.PriorityNormal,
		Input:     []byte(`{}`),
	}

	_, err := orchestrator.EnqueueTask(context.Background(), cmd)
	if err == nil {
		t.Fatal("expected error when feature flag is disabled")
	}
}

func TestOrchestrator_EnqueueTask_TaskTypeNotSupported(t *testing.T) {
	reg := NewAgentRegistry()
	_ = reg.Register(&mockAgentService{name: domain.AgentScheduler, taskType: "book"})

	orchestrator := NewAgentOrchestrator(
		reg,
		&mockTaskRepo{},
		&mockPublisher{},
		&mockSupervisor{allowExecution: true},
		&mockFeatureFlag{enabled: true},
	)

	cmd := domain.EnqueueTaskCommand{
		ClinicID:  "clinic-1",
		AgentName: domain.AgentScheduler,
		TaskType:  "send_email",
		Priority:  domain.PriorityNormal,
		Input:     []byte(`{}`),
	}

	_, err := orchestrator.EnqueueTask(context.Background(), cmd)
	if err == nil {
		t.Fatal("expected error for unsupported task type")
	}
}

func TestOrchestrator_EnqueueTask_CircuitOpen(t *testing.T) {
	reg := NewAgentRegistry()
	_ = reg.Register(&mockAgentService{name: domain.AgentScheduler, taskType: "book"})

	orchestrator := NewAgentOrchestrator(
		reg,
		&mockTaskRepo{},
		&mockPublisher{},
		&mockSupervisor{allowExecution: false},
		&mockFeatureFlag{enabled: true},
	)

	cmd := domain.EnqueueTaskCommand{
		ClinicID:  "clinic-1",
		AgentName: domain.AgentScheduler,
		TaskType:  "book",
		Priority:  domain.PriorityNormal,
		Input:     []byte(`{}`),
	}

	_, err := orchestrator.EnqueueTask(context.Background(), cmd)
	if err == nil {
		t.Fatal("expected error when circuit is open")
	}
}

func TestOrchestrator_CancelTask(t *testing.T) {
	reg := NewAgentRegistry()
	taskRepo := &mockTaskRepo{
		tasks: map[domain.AgentTaskID]*domain.AgentTask{
			"task-1": domain.NewAgentTask("task-1", domain.AgentScheduler, "clinic-1", "book", domain.PriorityNormal, json.RawMessage(`{}`), 3, "", nil),
		},
	}

	orchestrator := NewAgentOrchestrator(
		reg,
		taskRepo,
		&mockPublisher{},
		&mockSupervisor{allowExecution: true},
		&mockFeatureFlag{enabled: true},
	)

	err := orchestrator.CancelTask(context.Background(), "task-1", "no longer needed")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	task, _ := taskRepo.FindByID(context.Background(), "task-1")
	if task.Status != domain.TaskStatusCancelled {
		t.Errorf("expected CANCELLED status, got %s", task.Status)
	}
}

func TestOrchestrator_CancelTask_NotFound(t *testing.T) {
	reg := NewAgentRegistry()
	orchestrator := NewAgentOrchestrator(
		reg,
		&mockTaskRepo{},
		&mockPublisher{},
		&mockSupervisor{allowExecution: true},
		&mockFeatureFlag{enabled: true},
	)

	err := orchestrator.CancelTask(context.Background(), "nonexistent", "reason")
	if err == nil {
		t.Fatal("expected error for nonexistent task")
	}
}

func TestOrchestrator_GetTask(t *testing.T) {
	taskRepo := &mockTaskRepo{
		tasks: map[domain.AgentTaskID]*domain.AgentTask{
			"task-1": domain.NewAgentTask("task-1", domain.AgentScheduler, "clinic-1", "book", domain.PriorityNormal, json.RawMessage(`{}`), 3, "", nil),
		},
	}

	orchestrator := NewAgentOrchestrator(
		NewAgentRegistry(),
		taskRepo,
		&mockPublisher{},
		&mockSupervisor{allowExecution: true},
		&mockFeatureFlag{enabled: true},
	)

	task, err := orchestrator.GetTask(context.Background(), "task-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if task.ID != "task-1" {
		t.Errorf("expected task-1, got %s", task.ID)
	}
}

// --- Mocks ---

type mockAgentService struct {
	name     domain.AgentName
	taskType domain.TaskType
}

func (m *mockAgentService) Name() domain.AgentName                                   { return m.name }
func (m *mockAgentService) Version() string                                            { return "1.0.0" }
func (m *mockAgentService) CanHandle(ctx context.Context, tt domain.TaskType) bool     { return tt == m.taskType }
func (m *mockAgentService) Enqueue(ctx context.Context, cmd domain.EnqueueTaskCommand) (domain.AgentTaskID, error) {
	return domain.AgentTaskID("mock-" + string(m.name)), nil
}
func (m *mockAgentService) GetTask(ctx context.Context, id domain.AgentTaskID) (*domain.AgentTask, error) {
	return nil, domain.ErrTaskNotFound
}
func (m *mockAgentService) Cancel(ctx context.Context, id domain.AgentTaskID, reason string) error { return nil }
func (m *mockAgentService) GetMetrics(ctx context.Context, q domain.MetricsQuery) (domain.AgentMetrics, error) {
	return domain.AgentMetrics{}, nil
}

type mockTaskRepo struct {
	tasks map[domain.AgentTaskID]*domain.AgentTask
}

func (m *mockTaskRepo) Save(ctx context.Context, task *domain.AgentTask) error {
	if m.tasks == nil {
		m.tasks = make(map[domain.AgentTaskID]*domain.AgentTask)
	}
	m.tasks[task.ID] = task
	return nil
}

func (m *mockTaskRepo) FindByID(ctx context.Context, id domain.AgentTaskID) (*domain.AgentTask, error) {
	if m.tasks == nil {
		return nil, domain.ErrTaskNotFound
	}
	task, ok := m.tasks[id]
	if !ok {
		return nil, domain.ErrTaskNotFound
	}
	return task, nil
}

func (m *mockTaskRepo) FindPending(ctx context.Context, agentName domain.AgentName, limit int) ([]*domain.AgentTask, error) {
	return nil, nil
}

func (m *mockTaskRepo) UpdateStatus(ctx context.Context, id domain.AgentTaskID, status domain.AgentTaskStatus, output json.RawMessage) error {
	return nil
}

type mockPublisher struct{}

func (m *mockPublisher) Publish(ctx context.Context, topic string, payload interface{}) error { return nil }

type mockSupervisor struct {
	allowExecution bool
}

func (m *mockSupervisor) CanExecute(ctx context.Context, agentName domain.AgentName) (bool, error) {
	return m.allowExecution, nil
}
func (m *mockSupervisor) RecordSuccess(ctx context.Context, agentName domain.AgentName)        {}
func (m *mockSupervisor) RecordFailure(ctx context.Context, agentName domain.AgentName)        {}
func (m *mockSupervisor) GetRetryPolicy(agentName domain.AgentName) domain.RetryPolicy {
	return domain.RetryPolicy{MaxRetries: 3, InitialInterval: 1000, Multiplier: 2.0}
}
func (m *mockSupervisor) ShouldRetry(task *domain.AgentTask) bool {
	return task.RetryCount < task.MaxRetries
}
func (m *mockSupervisor) NextRetryInterval(task *domain.AgentTask) domain.RetryInterval {
	return domain.RetryInterval{Interval: 1000, Attempt: task.RetryCount + 1}
}

type mockFeatureFlag struct {
	enabled bool
}

func (m *mockFeatureFlag) IsEnabled(ctx context.Context, clinicID string, agentName domain.AgentName) (bool, error) {
	return m.enabled, nil
}
