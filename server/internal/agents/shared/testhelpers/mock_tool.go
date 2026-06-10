package testhelpers

import (
	"context"
	"encoding/json"

	"github.com/Lenstack/revenue_clinical_os/internal/agents/shared/domain"
)

// MockTool is a configurable mock implementation of the Tool interface.
type MockTool struct {
	mockName             domain.ToolName
	mockDescription      string
	mockSchema           domain.ToolSchema
	mockExecuteFunc      func(ctx context.Context, input json.RawMessage, agentCtx domain.AgentContext) (json.RawMessage, error)
	mockRequiresPerm     string
}

// NewMockTool creates a new MockTool with the given name.
func NewMockTool(name domain.ToolName) *MockTool {
	return &MockTool{
		mockName:   name,
		mockSchema: domain.ToolSchema{},
		mockExecuteFunc: func(ctx context.Context, input json.RawMessage, agentCtx domain.AgentContext) (json.RawMessage, error) {
			return json.RawMessage(`{"result":"ok"}`), nil
		},
	}
}

// Name returns the tool's name.
func (m *MockTool) Name() domain.ToolName {
	return m.mockName
}

// Description returns the tool's description.
func (m *MockTool) Description() string {
	return m.mockDescription
}

// Schema returns the tool's JSON Schema.
func (m *MockTool) Schema() domain.ToolSchema {
	return m.mockSchema
}

// Execute runs the mock execution function.
func (m *MockTool) Execute(ctx context.Context, input json.RawMessage, agentCtx domain.AgentContext) (json.RawMessage, error) {
	return m.mockExecuteFunc(ctx, input, agentCtx)
}

// RequiresPermission returns the required permission string.
func (m *MockTool) RequiresPermission() string {
	return m.mockRequiresPerm
}

// WithDescription sets the tool's description.
func (m *MockTool) WithDescription(desc string) *MockTool {
	m.mockDescription = desc
	return m
}

// WithSchema sets the tool's JSON Schema.
func (m *MockTool) WithSchema(schema domain.ToolSchema) *MockTool {
	m.mockSchema = schema
	return m
}

// WithExecuteFunc sets the tool's execute function.
func (m *MockTool) WithExecuteFunc(fn func(ctx context.Context, input json.RawMessage, agentCtx domain.AgentContext) (json.RawMessage, error)) *MockTool {
	m.mockExecuteFunc = fn
	return m
}

// WithRequiresPermission sets the required permission.
func (m *MockTool) WithRequiresPermission(perm string) *MockTool {
	m.mockRequiresPerm = perm
	return m
}
