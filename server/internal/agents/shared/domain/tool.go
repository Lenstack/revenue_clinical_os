package domain

import (
	"context"
	"encoding/json"
	"sync"
)

// ToolName is a type-safe identifier for a tool.
type ToolName string

// ToolSchema represents a JSON Schema draft-07 schema for a tool's parameters.
type ToolSchema map[string]interface{}

// AgentContext provides context information to tool executions.
type AgentContext struct {
	ClinicID  string
	UserID    string
	Role      string
	BranchID  string
	AgentName AgentName
}

// Tool is the interface every tool must implement.
type Tool interface {
	// Name returns the tool's unique name.
	Name() ToolName

	// Description returns a human-readable description of the tool.
	Description() string

	// Schema returns the JSON Schema for the tool's input parameters.
	Schema() ToolSchema

	// Execute runs the tool with the given input and agent context.
	Execute(ctx context.Context, input json.RawMessage, agentCtx AgentContext) (json.RawMessage, error)

	// RequiresPermission returns the permission string required to use this tool.
	// Empty string means no specific permission is required.
	RequiresPermission() string
}

// ToolRegistry is a thread-safe registry of tools by name.
type ToolRegistry struct {
	mu    sync.RWMutex
	tools map[ToolName]Tool
}

// NewToolRegistry creates a new empty ToolRegistry.
func NewToolRegistry() *ToolRegistry {
	return &ToolRegistry{
		tools: make(map[ToolName]Tool),
	}
}

// Register adds a tool to the registry. Returns an error if the tool name is already registered.
func (r *ToolRegistry) Register(tool Tool) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	name := tool.Name()
	if _, exists := r.tools[name]; exists {
		return ErrToolAlreadyRegistered
	}
	r.tools[name] = tool
	return nil
}

// Get retrieves a tool by name.
func (r *ToolRegistry) Get(name ToolName) (Tool, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	tool, ok := r.tools[name]
	return tool, ok
}

// List returns all registered tools.
func (r *ToolRegistry) List() []Tool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]Tool, 0, len(r.tools))
	for _, tool := range r.tools {
		result = append(result, tool)
	}
	return result
}

// GetSchemasForLLM returns tool schemas formatted for OpenAI function calling format.
func (r *ToolRegistry) GetSchemasForLLM() []map[string]interface{} {
	r.mu.RLock()
	defer r.mu.RUnlock()

	schemas := make([]map[string]interface{}, 0, len(r.tools))
	for _, tool := range r.tools {
		schema := map[string]interface{}{
			"type": "function",
			"function": map[string]interface{}{
				"name":        string(tool.Name()),
				"description": tool.Description(),
				"parameters":  tool.Schema(),
			},
		}
		schemas = append(schemas, schema)
	}
	return schemas
}
