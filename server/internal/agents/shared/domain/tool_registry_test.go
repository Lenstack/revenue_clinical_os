package domain

import (
	"context"
	"encoding/json"
	"sync"
	"testing"
)

func TestToolRegistry_RegisterAndGet(t *testing.T) {
	reg := NewToolRegistry()

	tool := &testTool{name: "get_stock", desc: "Get current stock"}
	err := reg.Register(tool)
	if err != nil {
		t.Fatalf("unexpected error registering tool: %v", err)
	}

	got, ok := reg.Get("get_stock")
	if !ok {
		t.Fatal("expected to find tool 'get_stock'")
	}
	if got.Name() != "get_stock" {
		t.Errorf("expected name 'get_stock', got %s", got.Name())
	}
}

func TestToolRegistry_RegisterDuplicate(t *testing.T) {
	reg := NewToolRegistry()

	tool1 := &testTool{name: "duplicate_tool"}
	tool2 := &testTool{name: "duplicate_tool"}

	err := reg.Register(tool1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	err = reg.Register(tool2)
	if err == nil {
		t.Fatal("expected error for duplicate registration")
	}
	if err != ErrToolAlreadyRegistered {
		t.Errorf("expected ErrToolAlreadyRegistered, got %v", err)
	}
}

func TestToolRegistry_GetNotFound(t *testing.T) {
	reg := NewToolRegistry()

	_, ok := reg.Get("nonexistent")
	if ok {
		t.Fatal("expected false for nonexistent tool")
	}
}

func TestToolRegistry_List(t *testing.T) {
	reg := NewToolRegistry()

	_ = reg.Register(&testTool{name: "tool_a"})
	_ = reg.Register(&testTool{name: "tool_b"})
	_ = reg.Register(&testTool{name: "tool_c"})

	tools := reg.List()
	if len(tools) != 3 {
		t.Errorf("expected 3 tools, got %d", len(tools))
	}
}

func TestToolRegistry_GetSchemasForLLM(t *testing.T) {
	reg := NewToolRegistry()

	schema := ToolSchema{
		"type": "object",
		"properties": map[string]interface{}{
			"date": map[string]interface{}{"type": "string"},
		},
	}
	_ = reg.Register(&testTool{name: "get_slots", desc: "Get available slots", schema: schema})

	schemas := reg.GetSchemasForLLM()
	if len(schemas) != 1 {
		t.Fatalf("expected 1 schema, got %d", len(schemas))
	}

	fn, ok := schemas[0]["function"].(map[string]interface{})
	if !ok {
		t.Fatal("expected function wrapper")
	}
	if fn["name"] != "get_slots" {
		t.Errorf("expected name 'get_slots', got %v", fn["name"])
	}
}

func TestToolRegistry_ConcurrentAccess(t *testing.T) {
	reg := NewToolRegistry()

	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			name := ToolName(rune('a' + i))
			_ = reg.Register(&testTool{name: name})
		}(i)
	}
	wg.Wait()

	tools := reg.List()
	if len(tools) != 10 {
		t.Errorf("expected 10 tools with concurrent registration, got %d", len(tools))
	}
}

func TestToolRegistry_ConcurrentReadWrite(t *testing.T) {
	reg := NewToolRegistry()
	_ = reg.Register(&testTool{name: "existing"})

	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		for i := 0; i < 100; i++ {
			reg.Register(&testTool{name: ToolName(rune('x' + i%26))})
		}
	}()

	go func() {
		defer wg.Done()
		for i := 0; i < 100; i++ {
			reg.List()
			reg.Get("existing")
			reg.GetSchemasForLLM()
		}
	}()

	wg.Wait()
}

// testTool is a minimal Tool implementation for testing.
type testTool struct {
	name   ToolName
	desc   string
	schema ToolSchema
}

func (t *testTool) Name() ToolName { return t.name }

func (t *testTool) Description() string {
	if t.desc == "" {
		return "test tool"
	}
	return t.desc
}

func (t *testTool) Schema() ToolSchema {
	if t.schema == nil {
		return ToolSchema{"type": "object"}
	}
	return t.schema
}

func (t *testTool) Execute(ctx context.Context, input json.RawMessage, agentCtx AgentContext) (json.RawMessage, error) {
	return json.RawMessage(`{"result":"ok"}`), nil
}

func (t *testTool) RequiresPermission() string { return "" }
