package testhelpers

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/Lenstack/revenue_clinical_os/internal/agents/shared/domain"
)

func TestMockLLMClient_PlanWithMatch(t *testing.T) {
	mock := NewMockLLMClient()

	expectedActions := []domain.PlannedAction{
		{ToolName: "get_slots", Input: json.RawMessage(`{"date":"2026-06-10"}`)},
	}
	mock.RegisterPlanResponse("book", PlanResponse{
		Actions: expectedActions,
	})

	actions, err := mock.Plan(context.Background(), "test prompt", json.RawMessage(`{"action":"book","date":"2026-06-10"}`), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(actions) != 1 {
		t.Fatalf("expected 1 action, got %d", len(actions))
	}
	if actions[0].ToolName != "get_slots" {
		t.Errorf("expected 'get_slots', got %s", actions[0].ToolName)
	}
}

func TestMockLLMClient_PlanNoMatch(t *testing.T) {
	mock := NewMockLLMClient()

	mock.RegisterPlanResponse("book", PlanResponse{
		Actions: []domain.PlannedAction{{ToolName: "get_slots"}},
	})

	_, err := mock.Plan(context.Background(), "test", json.RawMessage(`{"action":"cancel"}`), nil)
	if err == nil {
		t.Fatal("expected ErrNoResponseConfigured for non-matching input")
	}
	if err != domain.ErrNoResponseConfigured {
		t.Errorf("expected ErrNoResponseConfigured, got %v", err)
	}
}

func TestMockLLMClient_PlanWithError(t *testing.T) {
	mock := NewMockLLMClient()

	mock.RegisterPlanResponse("test", PlanResponse{
		Actions: nil,
		Error:   domain.ErrAgentNotRegistered,
	})

	_, err := mock.Plan(context.Background(), "test", json.RawMessage(`{"test":true}`), nil)
	if err == nil {
		t.Fatal("expected error from mock")
	}
}

func TestMockLLMClient_ReflectWithMatch(t *testing.T) {
	mock := NewMockLLMClient()

	expectedReflections := []domain.Reflection{
		{Content: "Everything went well"},
	}
	mock.RegisterReflectResponse(ReflectResponse{
		Reflections: expectedReflections,
	})

	task := domain.NewAgentTask("task-1", domain.AgentScheduler, "clinic-1", "book", domain.PriorityNormal, json.RawMessage(`{}`), 3, "", nil)
	reflections, err := mock.Reflect(context.Background(), task)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(reflections) != 1 {
		t.Fatalf("expected 1 reflection, got %d", len(reflections))
	}
	if reflections[0].Content != "Everything went well" {
		t.Errorf("unexpected reflection content: %s", reflections[0].Content)
	}
}

func TestMockLLMClient_ReflectError(t *testing.T) {
	mock := NewMockLLMClient()
	mock.RegisterReflectResponse(ReflectResponse{
		Error: domain.ErrAgentNotRegistered,
	})

	task := domain.NewAgentTask("task-1", domain.AgentScheduler, "clinic-1", "book", domain.PriorityNormal, json.RawMessage(`{}`), 3, "", nil)
	_, err := mock.Reflect(context.Background(), task)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestMockLLMClient_LastMatchWins(t *testing.T) {
	mock := NewMockLLMClient()

	mock.RegisterPlanResponse("book", PlanResponse{
		Actions: []domain.PlannedAction{{ToolName: "first_match"}},
	})
	mock.RegisterPlanResponse("book", PlanResponse{
		Actions: []domain.PlannedAction{{ToolName: "last_match"}},
	})

	actions, err := mock.Plan(context.Background(), "test", json.RawMessage(`{"action":"book"}`), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(actions) != 1 || actions[0].ToolName != "last_match" {
		t.Errorf("expected last match to win, got %v", actions)
	}
}

func TestMockLLMClient_EmptyPlanResponse(t *testing.T) {
	mock := NewMockLLMClient()

	mock.RegisterPlanResponse("test", PlanResponse{
		Actions: []domain.PlannedAction{},
	})

	actions, err := mock.Plan(context.Background(), "test", json.RawMessage(`{"test":true}`), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(actions) != 0 {
		t.Errorf("expected 0 actions, got %d", len(actions))
	}
}

func TestMockTool(t *testing.T) {
	tool := NewMockTool("test_tool").
		WithDescription("A test tool").
		WithSchema(domain.ToolSchema{"type": "object"}).
		WithRequiresPermission("test:perm")

	if tool.Name() != "test_tool" {
		t.Errorf("expected 'test_tool', got %s", tool.Name())
	}
	if tool.Description() != "A test tool" {
		t.Errorf("expected 'A test tool', got %s", tool.Description())
	}
	if tool.RequiresPermission() != "test:perm" {
		t.Errorf("expected 'test:perm', got %s", tool.RequiresPermission())
	}

	result, err := tool.Execute(context.Background(), json.RawMessage(`{}`), domain.AgentContext{ClinicID: "clinic-1"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var res map[string]string
	if err := json.Unmarshal(result, &res); err != nil {
		t.Fatalf("unmarshal error: %v", err)
	}
	if res["result"] != "ok" {
		t.Errorf("expected 'ok', got %s", res["result"])
	}
}

func TestAgentTaskBuilder_Defaults(t *testing.T) {
	builder := NewAgentTaskBuilder()
	task := builder.Build()

	if task.ID != "test-task-id" {
		t.Errorf("expected 'test-task-id', got %s", task.ID)
	}
	if task.AgentName != domain.AgentScheduler {
		t.Errorf("expected scheduler, got %s", task.AgentName)
	}
	if task.Status != domain.TaskStatusPending {
		t.Errorf("expected PENDING, got %s", task.Status)
	}
}

func TestAgentTaskBuilder_Fluent(t *testing.T) {
	task := NewAgentTaskBuilder().
		WithID("custom-id").
		WithAgentName(domain.AgentCollector).
		WithStatus(domain.TaskStatusRunning).
		WithClinicID("clinic-99").
		WithTaskType("collect_debt").
		Build()

	if task.ID != "custom-id" {
		t.Errorf("expected 'custom-id', got %s", task.ID)
	}
	if task.AgentName != domain.AgentCollector {
		t.Errorf("expected collector, got %s", task.AgentName)
	}
	if task.Status != domain.TaskStatusRunning {
		t.Errorf("expected RUNNING, got %s", task.Status)
	}
	if task.ClinicID != "clinic-99" {
		t.Errorf("expected 'clinic-99', got %s", task.ClinicID)
	}
	if task.TaskType != "collect_debt" {
		t.Errorf("expected 'collect_debt', got %s", task.TaskType)
	}
}

func TestAgentTaskBuilder_StatusShortcuts(t *testing.T) {
	tests := []struct {
		name   string
		setup  func(*AgentTaskBuilder) *AgentTaskBuilder
		status domain.AgentTaskStatus
	}{
		{"Pending", func(b *AgentTaskBuilder) *AgentTaskBuilder { return b.Pending() }, domain.TaskStatusPending},
		{"Running", func(b *AgentTaskBuilder) *AgentTaskBuilder { return b.Running() }, domain.TaskStatusRunning},
		{"Completed", func(b *AgentTaskBuilder) *AgentTaskBuilder { return b.Completed() }, domain.TaskStatusCompleted},
		{"Failed", func(b *AgentTaskBuilder) *AgentTaskBuilder { return b.Failed() }, domain.TaskStatusFailed},
		{"WaitingHuman", func(b *AgentTaskBuilder) *AgentTaskBuilder { return b.WaitingHuman() }, domain.TaskStatusWaitingHuman},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			task := tt.setup(NewAgentTaskBuilder()).Build()
			if task.Status != tt.status {
				t.Errorf("expected %s, got %s", tt.status, task.Status)
			}
		})
	}
}

func TestAgentTaskBuilder_WithInput(t *testing.T) {
	input := json.RawMessage(`{"action":"test"}`)
	task := NewAgentTaskBuilder().WithInput(input).Build()

	if string(task.Input) != `{"action":"test"}` {
		t.Errorf("Input = %s, want %s", string(task.Input), `{"action":"test"}`)
	}
}

func TestAgentTaskBuilder_WithOutput(t *testing.T) {
	output := json.RawMessage(`{"result":"success"}`)
	task := NewAgentTaskBuilder().WithOutput(output).Build()

	if task.Output == nil {
		t.Fatal("Output should not be nil")
	}
	if string(*task.Output) != `{"result":"success"}` {
		t.Errorf("Output = %s, want %s", string(*task.Output), `{"result":"success"}`)
	}
}

func TestAgentTaskBuilder_WithRetryCount(t *testing.T) {
	task := NewAgentTaskBuilder().WithRetryCount(5).Build()
	if task.RetryCount != 5 {
		t.Errorf("RetryCount = %d, want 5", task.RetryCount)
	}
}

func TestAgentTaskBuilder_WithMaxRetries(t *testing.T) {
	task := NewAgentTaskBuilder().WithMaxRetries(10).Build()
	if task.MaxRetries != 10 {
		t.Errorf("MaxRetries = %d, want 10", task.MaxRetries)
	}
}

func TestAgentTaskBuilder_WithCorrelationID(t *testing.T) {
	task := NewAgentTaskBuilder().WithCorrelationID("corr-123").Build()
	if task.CorrelationID != "corr-123" {
		t.Errorf("CorrelationID = %s, want 'corr-123'", task.CorrelationID)
	}
}

func TestAgentTaskBuilder_WithDeadline(t *testing.T) {
	deadline := time.Now().Add(1 * time.Hour)
	task := NewAgentTaskBuilder().WithDeadline(deadline).Build()

	if task.Deadline == nil {
		t.Fatal("Deadline should not be nil")
	}
	if !task.Deadline.Equal(deadline) {
		t.Errorf("Deadline = %v, want %v", task.Deadline, deadline)
	}
}

func TestAgentTaskBuilder_WithActions(t *testing.T) {
	actions := []domain.AgentAction{
		{ToolName: "get_slots", Input: json.RawMessage(`{}`)},
		{ToolName: "book_slot", Input: json.RawMessage(`{}`)},
	}
	task := NewAgentTaskBuilder().WithActions(actions).Build()

	if len(task.Actions) != 2 {
		t.Fatalf("Actions length = %d, want 2", len(task.Actions))
	}
	if task.Actions[0].ToolName != "get_slots" {
		t.Errorf("Actions[0].ToolName = %s, want 'get_slots'", task.Actions[0].ToolName)
	}
	if task.Actions[1].ToolName != "book_slot" {
		t.Errorf("Actions[1].ToolName = %s, want 'book_slot'", task.Actions[1].ToolName)
	}
}

func TestAgentTaskBuilder_WithReflections(t *testing.T) {
	reflections := []domain.Reflection{
		{Content: "Step 1 completed"},
		{Content: "Step 2 completed"},
	}
	task := NewAgentTaskBuilder().WithReflections(reflections).Build()

	if len(task.Reflections) != 2 {
		t.Fatalf("Reflections length = %d, want 2", len(task.Reflections))
	}
	if task.Reflections[0].Content != "Step 1 completed" {
		t.Errorf("Reflections[0].Content = %s, want 'Step 1 completed'", task.Reflections[0].Content)
	}
}

func TestAgentTaskBuilder_WithPriority(t *testing.T) {
	task := NewAgentTaskBuilder().WithPriority(domain.PriorityHigh).Build()
	if task.Priority != domain.PriorityHigh {
		t.Errorf("Priority = %s, want HIGH", task.Priority)
	}
}

func TestAgentTaskBuilder_FluentFullChain(t *testing.T) {
	deadline := time.Now().Add(2 * time.Hour)
	actions := []domain.AgentAction{{ToolName: "test_action"}}
	reflections := []domain.Reflection{{Content: "reflect"}}

	task := NewAgentTaskBuilder().
		WithID("full-id").
		WithAgentName(domain.AgentCollector).
		WithClinicID("clinic-42").
		WithTaskType("full_test").
		WithPriority(domain.PriorityLow).
		WithStatus(domain.TaskStatusFailed).
		WithInput(json.RawMessage(`{"full":true}`)).
		WithOutput(json.RawMessage(`{"result":"done"}`)).
		WithRetryCount(7).
		WithMaxRetries(15).
		WithCorrelationID("corr-full").
		WithDeadline(deadline).
		WithActions(actions).
		WithReflections(reflections).
		Build()

	if task.ID != "full-id" {
		t.Errorf("ID = %s, want 'full-id'", task.ID)
	}
	if task.AgentName != domain.AgentCollector {
		t.Errorf("AgentName = %s, want collector", task.AgentName)
	}
	if task.ClinicID != "clinic-42" {
		t.Errorf("ClinicID = %s, want 'clinic-42'", task.ClinicID)
	}
	if task.TaskType != "full_test" {
		t.Errorf("TaskType = %s, want 'full_test'", task.TaskType)
	}
	if task.Priority != domain.PriorityLow {
		t.Errorf("Priority = %s, want LOW", task.Priority)
	}
	if task.Status != domain.TaskStatusFailed {
		t.Errorf("Status = %s, want FAILED", task.Status)
	}
	if string(task.Input) != `{"full":true}` {
		t.Errorf("Input = %s, want {'full':true}", string(task.Input))
	}
	if task.Output == nil || string(*task.Output) != `{"result":"done"}` {
		t.Errorf("Output = %v, want {'result':'done'}", task.Output)
	}
	if task.RetryCount != 7 {
		t.Errorf("RetryCount = %d, want 7", task.RetryCount)
	}
	if task.MaxRetries != 15 {
		t.Errorf("MaxRetries = %d, want 15", task.MaxRetries)
	}
	if task.CorrelationID != "corr-full" {
		t.Errorf("CorrelationID = %s, want 'corr-full'", task.CorrelationID)
	}
	if task.Deadline == nil || !task.Deadline.Equal(deadline) {
		t.Error("Deadline not set correctly")
	}
	if len(task.Actions) != 1 || task.Actions[0].ToolName != "test_action" {
		t.Error("Actions not set correctly")
	}
	if len(task.Reflections) != 1 || task.Reflections[0].Content != "reflect" {
		t.Error("Reflections not set correctly")
	}
}

func TestRegisterPlanResponseFunc(t *testing.T) {
	mock := NewMockLLMClient()

	mock.RegisterPlanResponseFunc(func(s string) bool {
		return s == `{"test":"custom"}`
	}, PlanResponse{
		Actions: []domain.PlannedAction{{ToolName: "custom_action"}},
	})

	actions, err := mock.Plan(context.Background(), "test", json.RawMessage(`{"test":"custom"}`), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(actions) != 1 || actions[0].ToolName != "custom_action" {
		t.Errorf("expected custom_action, got %v", actions)
	}
}

func TestRegisterReflectResponseFunc(t *testing.T) {
	mock := NewMockLLMClient()

	mock.RegisterReflectResponseFunc(func(task *domain.AgentTask) bool {
		return task.ClinicID == "clinic-1"
	}, ReflectResponse{
		Reflections: []domain.Reflection{{Content: "custom reflect"}},
	})

	task := domain.NewAgentTask("task-1", domain.AgentScheduler, "clinic-1", "book", domain.PriorityNormal, json.RawMessage(`{}`), 3, "", nil)
	reflections, err := mock.Reflect(context.Background(), task)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(reflections) != 1 || reflections[0].Content != "custom reflect" {
		t.Errorf("expected custom reflect, got %v", reflections)
	}
}

func TestRegisterReflectResponseFunc_NoMatch(t *testing.T) {
	mock := NewMockLLMClient()

	mock.RegisterReflectResponseFunc(func(task *domain.AgentTask) bool {
		return false
	}, ReflectResponse{
		Reflections: []domain.Reflection{{Content: "never"}},
	})

	task := domain.NewAgentTask("task-1", domain.AgentScheduler, "clinic-1", "book", domain.PriorityNormal, json.RawMessage(`{}`), 3, "", nil)
	_, err := mock.Reflect(context.Background(), task)
	if err == nil {
		t.Fatal("expected ErrNoResponseConfigured for non-matching func")
	}
}

func TestAssertExpectations_NoOp(t *testing.T) {
	mock := NewMockLLMClient()
	// Should not panic
	mock.AssertExpectations(t)
}
