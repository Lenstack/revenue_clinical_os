package application

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/Lenstack/revenue_clinical_os/internal/agents/shared/domain"
)

// LLMClient defines the interface for LLM interactions.
type LLMClient interface {
	// Plan generates a plan of tool calls for a given task input.
	Plan(ctx context.Context, systemPrompt string, input json.RawMessage, tools []domain.ToolSchema) ([]domain.PlannedAction, error)

	// Reflect generates reflections on task execution.
	Reflect(ctx context.Context, task *domain.AgentTask) ([]domain.Reflection, error)
}

// ToolResolver resolves tools by name for execution.
type ToolResolver interface {
	Get(name domain.ToolName) (domain.Tool, bool)
}

// AgentExecutor implements the ReAct cycle: Perceive -> Plan -> Execute -> Reflect.
type AgentExecutor struct {
	llmClient   LLMClient
	toolReg     ToolResolver
	memoryStore domain.AgentMemoryRepository
	taskRepo    domain.AgentTaskRepository
	publisher   domain.EventPublisher
	supervisor  domain.AgentSupervisor
}

// NewAgentExecutor creates a new AgentExecutor.
func NewAgentExecutor(
	llmClient LLMClient,
	toolReg ToolResolver,
	memoryStore domain.AgentMemoryRepository,
	taskRepo domain.AgentTaskRepository,
	publisher domain.EventPublisher,
	supervisor domain.AgentSupervisor,
) *AgentExecutor {
	return &AgentExecutor{
		llmClient:   llmClient,
		toolReg:     toolReg,
		memoryStore: memoryStore,
		taskRepo:    taskRepo,
		publisher:   publisher,
		supervisor:  supervisor,
	}
}

// Execute runs the full ReAct cycle for a given task.
func (e *AgentExecutor) Execute(ctx context.Context, task *domain.AgentTask) error {
	// 0. Check circuit breaker
	canExec, err := e.supervisor.CanExecute(ctx, task.AgentName)
	if err != nil {
		return fmt.Errorf("supervisor check: %w", err)
	}
	if !canExec {
		return domain.ErrCircuitOpen
	}

	// 1. PERCEIVE: Load agent memory and set task as running
	if err := task.Start(); err != nil {
		return fmt.Errorf("start task: %w", err)
	}

	// Persist the RUNNING status
	if err := e.taskRepo.Save(ctx, task); err != nil {
		return fmt.Errorf("persist running task: %w", err)
	}

	// Load memory for the subject
	memory, err := e.memoryStore.Find(ctx, task.AgentName, task.ClinicID, task.ClinicID, "clinic")
	if err != nil {
		// If not found, create empty memory (first interaction)
		memory = &domain.AgentMemory{
			AgentName:   task.AgentName,
			ClinicID:    task.ClinicID,
			SubjectID:   task.ClinicID,
			SubjectType: "clinic",
			ShortTerm:   make(map[string]interface{}),
		}
	}
	task.Memory = memory

	// Build system prompt with memory context
	systemPrompt := fmt.Sprintf(
		"You are the %s agent for DentalOS. "+
			"Your task type is %s. "+
			"Use the available tools to complete the task. "+
			"Memory context: %s",
		task.AgentName,
		task.TaskType,
		string(mustMarshal(memory.ShortTerm)),
	)

	// 2. PLAN: Call LLM to generate a plan
	plannedActions, err := e.llmClient.Plan(ctx, systemPrompt, task.Input, nil)
	if err != nil {
		e.supervisor.RecordFailure(ctx, task.AgentName)
		_ = task.WaitForHuman(domain.EscalationMaxRetries, fmt.Sprintf("LLM planning failed: %s", err.Error()))
		_ = e.taskRepo.Save(ctx, task)
		return fmt.Errorf("planning failed: %w", err)
	}

	task.ExecutionPlan = plannedActions

	// 3. EXECUTE: Run each planned action
	for i, action := range plannedActions {
		startTime := time.Now()

		tool, ok := e.toolReg.Get(action.ToolName)
		if !ok {
			// Record as skipped
			task.ExecutionPlan[i].Status = "SKIPPED"
			task.ExecutionPlan[i].Error = fmt.Sprintf("tool %q not found", action.ToolName)
			continue
		}

		// Check permission
		perm := tool.RequiresPermission()
		if perm != "" {
			// Permission check would go here against the agent context
		}

		// Build agent context
		agentCtx := domain.AgentContext{
			ClinicID:  task.ClinicID,
			AgentName: task.AgentName,
		}

		// Execute tool
		output, execErr := tool.Execute(ctx, action.Input, agentCtx)
		duration := time.Since(startTime).Milliseconds()

		if execErr != nil {
			task.ExecutionPlan[i].Status = "FAILED"
			task.ExecutionPlan[i].Error = execErr.Error()
			task.ExecutionPlan[i].CompletedAt = ptrInt64(time.Now().Unix())

			agentAction := domain.AgentAction{
				ToolName:   action.ToolName,
				Input:      action.Input,
				Error:      execErr.Error(),
				DurationMs: duration,
				Status:     "FAILED",
			}
			task.AddAction(agentAction)

			// Check if we should retry or escalate
			if !e.supervisor.ShouldRetry(task) {
				_ = task.WaitForHuman(domain.EscalationMaxRetries,
					fmt.Sprintf("Tool %q failed after max retries: %s", action.ToolName, execErr.Error()))
				e.supervisor.RecordFailure(ctx, task.AgentName)
				_ = e.taskRepo.Save(ctx, task)
				return fmt.Errorf("tool %q failed: %w", action.ToolName, execErr)
			}
		} else {
			task.ExecutionPlan[i].Status = "SUCCEEDED"
			task.ExecutionPlan[i].Output = output
			task.ExecutionPlan[i].CompletedAt = ptrInt64(time.Now().Unix())

			agentAction := domain.AgentAction{
				ToolName:   action.ToolName,
				Input:      action.Input,
				Output:     output,
				DurationMs: duration,
				Status:     "SUCCEEDED",
			}
			task.AddAction(agentAction)
		}
	}

	// 4. REFLECT: Update memory and generate reflections
	memory.ShortTerm["last_execution"] = map[string]interface{}{
		"task_id":     string(task.ID),
		"actions":     len(task.Actions),
		"completed_at": time.Now().Unix(),
	}
	if err := e.memoryStore.Save(ctx, memory); err != nil {
		return fmt.Errorf("save memory: %w", err)
	}

	// Generate reflections via LLM
	reflections, err := e.llmClient.Reflect(ctx, task)
	if err == nil {
		for _, r := range reflections {
			task.AddReflection(r)
		}
	}

	// Complete the task
	if err := task.Complete(); err != nil {
		return fmt.Errorf("complete task: %w", err)
	}

	e.supervisor.RecordSuccess(ctx, task.AgentName)

	// Persist final state
	if err := e.taskRepo.Save(ctx, task); err != nil {
		return fmt.Errorf("persist completed task: %w", err)
	}

	// Publish completion event
	if err := e.publisher.Publish(ctx, "agent.task.completed", task); err != nil {
		return fmt.Errorf("publish completion event: %w", err)
	}

	return nil
}

func mustMarshal(v interface{}) []byte {
	data, _ := json.Marshal(v)
	return data
}

func ptrInt64(v int64) *int64 {
	return &v
}
