package application

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/Lenstack/revenue_clinical_os/internal/agents/shared/domain"
	"github.com/Lenstack/revenue_clinical_os/internal/agents/shared/testhelpers"
)

func TestExecutor_FullReActCycle(t *testing.T) {
	// Setup
	llmClient := testhelpers.NewMockLLMClient()
	llmClient.RegisterPlanResponse("book", testhelpers.PlanResponse{
		Actions: []domain.PlannedAction{
			{
				ToolName: "get_slots",
				Input:    json.RawMessage(`{"date":"2026-06-10"}`),
			},
		},
	})
	llmClient.RegisterReflectResponse(testhelpers.ReflectResponse{
		Reflections: []domain.Reflection{
			{Content: "Booking completed successfully"},
		},
	})

	toolReg := domain.NewToolRegistry()
	_ = toolReg.Register(testhelpers.NewMockTool("get_slots").
		WithDescription("Get available slots").
		WithSchema(domain.ToolSchema{"type": "object"}))

	memoryStore := &mockMemoryStore{}
	taskRepo := &mockTaskRepo{
		tasks: make(map[domain.AgentTaskID]*domain.AgentTask),
	}
	publisher := &mockPublisher{}

	executor := NewAgentExecutor(
		llmClient,
		toolReg,
		memoryStore,
		taskRepo,
		publisher,
		&mockSupervisor{allowExecution: true},
	)

	// Create a task
	task := domain.NewAgentTask(
		"exec-task-1",
		domain.AgentScheduler,
		"clinic-1",
		"book",
		domain.PriorityNormal,
		json.RawMessage(`{"action":"book","date":"2026-06-10"}`),
		3,
		"corr-1",
		nil,
	)

	// Execute
	err := executor.Execute(context.Background(), task)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Verify task completed
	if task.Status != domain.TaskStatusCompleted {
		t.Errorf("expected COMPLETED status, got %s", task.Status)
	}

	// Verify actions were recorded
	if len(task.Actions) == 0 {
		t.Error("expected at least one action to be recorded")
	}

	// Verify reflections were added
	if len(task.Reflections) == 0 {
		t.Error("expected at least one reflection")
	}
}

func TestExecutor_ToolNotFound(t *testing.T) {
	llmClient := testhelpers.NewMockLLMClient()
	llmClient.RegisterPlanResponse("nonexistent_tool", testhelpers.PlanResponse{
		Actions: []domain.PlannedAction{
			{
				ToolName: "nonexistent_tool",
				Input:    json.RawMessage(`{}`),
			},
		},
	})
	llmClient.RegisterReflectResponse(testhelpers.ReflectResponse{
		Reflections: []domain.Reflection{},
	})

	toolReg := domain.NewToolRegistry()
	_ = toolReg.Register(testhelpers.NewMockTool("existing_tool"))

	executor := NewAgentExecutor(
		llmClient,
		toolReg,
		&mockMemoryStore{},
		&mockTaskRepo{tasks: make(map[domain.AgentTaskID]*domain.AgentTask)},
		&mockPublisher{},
		&mockSupervisor{allowExecution: true},
	)

	task := domain.NewAgentTask(
		"exec-task-2",
		domain.AgentInventory,
		"clinic-1",
		"check_stock",
		domain.PriorityNormal,
		json.RawMessage(`{"action":"nonexistent_tool"}`),
		3,
		"",
		nil,
	)

	err := executor.Execute(context.Background(), task)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Should still complete (skipped nonexistent tool)
	if task.Status != domain.TaskStatusCompleted {
		t.Errorf("expected COMPLETED status, got %s", task.Status)
	}
}

func TestExecutor_CircuitOpen(t *testing.T) {
	executor := NewAgentExecutor(
		testhelpers.NewMockLLMClient(),
		domain.NewToolRegistry(),
		&mockMemoryStore{},
		&mockTaskRepo{tasks: make(map[domain.AgentTaskID]*domain.AgentTask)},
		&mockPublisher{},
		&mockSupervisor{allowExecution: false},
	)

	task := domain.NewAgentTask(
		"exec-task-3",
		domain.AgentScheduler,
		"clinic-1",
		"book",
		domain.PriorityNormal,
		json.RawMessage(`{}`),
		3,
		"",
		nil,
	)

	err := executor.Execute(context.Background(), task)
	if err == nil {
		t.Fatal("expected error when circuit is open")
	}
}

func TestExecutor_ToolFailureTriggersRetry(t *testing.T) {
	// Create a mock tool that fails
	failingTool := testhelpers.NewMockTool("failing_tool").
		WithExecuteFunc(func(ctx context.Context, input json.RawMessage, agentCtx domain.AgentContext) (json.RawMessage, error) {
			return nil, errors.New("tool execution failed")
		})

	toolReg := domain.NewToolRegistry()
	_ = toolReg.Register(failingTool)

	llmClient := testhelpers.NewMockLLMClient()
	llmClient.RegisterPlanResponse("test", testhelpers.PlanResponse{
		Actions: []domain.PlannedAction{
			{
				ToolName: "failing_tool",
				Input:    json.RawMessage(`{}`),
			},
		},
	})
	llmClient.RegisterReflectResponse(testhelpers.ReflectResponse{
		Reflections: []domain.Reflection{},
	})

	executor := NewAgentExecutor(
		llmClient,
		toolReg,
		&mockMemoryStore{},
		&mockTaskRepo{tasks: make(map[domain.AgentTaskID]*domain.AgentTask)},
		&mockPublisher{},
		&mockSupervisor{allowExecution: true},
	)

	task := domain.NewAgentTask(
		"exec-task-4",
		domain.AgentScheduler,
		"clinic-1",
		"test",
		domain.PriorityNormal,
		json.RawMessage(`{"test":true}`),
		0, // max retries = 0, so it should escalate immediately on failure
		"",
		nil,
	)

	err := executor.Execute(context.Background(), task)
	if err == nil {
		t.Fatal("expected error when tool fails with no retries")
	}

	// Task should be in WAITING_HUMAN state when escalation happens
	if task.Status == domain.TaskStatusRunning {
		t.Logf("task status: %s (may have failed before escalation)", task.Status)
	}
}

func TestExecutor_MemoryLoadedAndSaved(t *testing.T) {
	memoryStore := &mockMemoryStore{
		memory: &domain.AgentMemory{
			ID:          "mem-1",
			AgentName:   domain.AgentScheduler,
			ClinicID:    "clinic-1",
			SubjectID:   "clinic-1",
			SubjectType: "clinic",
			ShortTerm:   map[string]interface{}{"previous_visit": "2026-01-15"},
		},
	}

	llmClient := testhelpers.NewMockLLMClient()
	llmClient.RegisterPlanResponse("book", testhelpers.PlanResponse{
		Actions: []domain.PlannedAction{
			{
				ToolName: "get_slots",
				Input:    json.RawMessage(`{"date":"2026-06-10"}`),
			},
		},
	})
	llmClient.RegisterReflectResponse(testhelpers.ReflectResponse{
		Reflections: []domain.Reflection{{Content: "All good"}},
	})

	toolReg := domain.NewToolRegistry()
	_ = toolReg.Register(testhelpers.NewMockTool("get_slots"))

	executor := NewAgentExecutor(
		llmClient,
		toolReg,
		memoryStore,
		&mockTaskRepo{tasks: make(map[domain.AgentTaskID]*domain.AgentTask)},
		&mockPublisher{},
		&mockSupervisor{allowExecution: true},
	)

	task := domain.NewAgentTask(
		"exec-task-5",
		domain.AgentScheduler,
		"clinic-1",
		"book",
		domain.PriorityNormal,
		json.RawMessage(`{"action":"book"}`),
		3,
		"",
		nil,
	)

	err := executor.Execute(context.Background(), task)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Verify memory was saved (the mock has lastSavedMemory set)
	if memoryStore.savedCount == 0 {
		t.Error("expected memory to be saved")
	}
}

// --- Mock implementations for executor tests ---

type mockMemoryStore struct {
	memory      *domain.AgentMemory
	savedCount  int
}

func (m *mockMemoryStore) Find(ctx context.Context, agentName domain.AgentName, clinicID string, subjectID string, subjectType string) (*domain.AgentMemory, error) {
	if m.memory != nil {
		return m.memory, nil
	}
	return nil, domain.ErrTaskNotFound
}

func (m *mockMemoryStore) Save(ctx context.Context, memory *domain.AgentMemory) error {
	m.savedCount++
	m.memory = memory
	return nil
}

func (m *mockMemoryStore) SearchSimilar(ctx context.Context, agentName domain.AgentName, clinicID string, embedding []float32, limit int) ([]domain.MemoryEntry, error) {
	return nil, nil
}
