package testhelpers

import (
	"context"
	"encoding/json"
	"sync"

	"github.com/Lenstack/revenue_clinical_os/internal/agents/shared/domain"
)

// PlanResponse represents the expected response from a Plan call.
type PlanResponse struct {
	Actions []domain.PlannedAction
	Error   error
}

// ReflectResponse represents the expected response from a Reflect call.
type ReflectResponse struct {
	Reflections []domain.Reflection
	Error       error
}

// planExpectation stores a matcher and response for Plan calls.
type planExpectation struct {
	matcher  func(string) bool
	response PlanResponse
}

// reflectExpectation stores a matcher and response for Reflect calls.
type reflectExpectation struct {
	matcher  func(*domain.AgentTask) bool
	response ReflectResponse
}

// MockLLMClient is a deterministic mock for the LLMClient interface.
type MockLLMClient struct {
	mu                 sync.RWMutex
	planExpectations   []planExpectation
	reflectExpectations []reflectExpectation
}

// NewMockLLMClient creates a new MockLLMClient.
func NewMockLLMClient() *MockLLMClient {
	return &MockLLMClient{}
}

// RegisterPlanResponse registers a response for a Plan call that matches the given input substring.
func (m *MockLLMClient) RegisterPlanResponse(inputMatch string, response PlanResponse) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.planExpectations = append(m.planExpectations, planExpectation{
		matcher: func(s string) bool {
			return contains(s, inputMatch)
		},
		response: response,
	})
}

// RegisterPlanResponseFunc registers a response for a Plan call using a custom matcher.
func (m *MockLLMClient) RegisterPlanResponseFunc(matcher func(string) bool, response PlanResponse) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.planExpectations = append(m.planExpectations, planExpectation{
		matcher:  matcher,
		response: response,
	})
}

// RegisterReflectResponse registers a response for a Reflect call.
func (m *MockLLMClient) RegisterReflectResponse(response ReflectResponse) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.reflectExpectations = append(m.reflectExpectations, reflectExpectation{
		matcher: func(task *domain.AgentTask) bool {
			return true // match any
		},
		response: response,
	})
}

// RegisterReflectResponseFunc registers a response for a Reflect call using a custom matcher.
func (m *MockLLMClient) RegisterReflectResponseFunc(matcher func(*domain.AgentTask) bool, response ReflectResponse) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.reflectExpectations = append(m.reflectExpectations, reflectExpectation{
		matcher:  matcher,
		response: response,
	})
}

// Plan implements the LLMClient interface. Last registered matching expectation wins.
func (m *MockLLMClient) Plan(ctx context.Context, systemPrompt string, input json.RawMessage, tools []domain.ToolSchema) ([]domain.PlannedAction, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	inputStr := string(input)
	// Iterate in reverse: last registered matching expectation wins
	for i := len(m.planExpectations) - 1; i >= 0; i-- {
		exp := m.planExpectations[i]
		if exp.matcher(inputStr) {
			if exp.response.Error != nil {
				return nil, exp.response.Error
			}
			return exp.response.Actions, nil
		}
	}

	return nil, domain.ErrNoResponseConfigured
}

// Reflect implements the LLMClient interface. Last registered matching expectation wins.
func (m *MockLLMClient) Reflect(ctx context.Context, task *domain.AgentTask) ([]domain.Reflection, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	for i := len(m.reflectExpectations) - 1; i >= 0; i-- {
		exp := m.reflectExpectations[i]
		if exp.matcher(task) {
			if exp.response.Error != nil {
				return nil, exp.response.Error
			}
			return exp.response.Reflections, nil
		}
	}

	return nil, domain.ErrNoResponseConfigured
}

// AssertExpectations is a no-op in this simplified implementation.
func (m *MockLLMClient) AssertExpectations(t interface{}) {
	// In a full implementation, this would verify all expectations were met.
}

func contains(s, substr string) bool {
	return len(substr) == 0 || findSubstring(s, substr)
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		match := true
		for j := 0; j < len(substr); j++ {
			if s[i+j] != substr[j] {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}
