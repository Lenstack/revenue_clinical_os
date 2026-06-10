package application

import (
	"testing"
	"time"

	"github.com/Lenstack/revenue_clinical_os/internal/agents/shared/domain"
)

func TestCircuitBreaker_ClosedToOpen(t *testing.T) {
	cb := NewCircuitBreaker(3, time.Minute)

	// Initially closed = requests pass
	if !cb.allowRequest() {
		t.Error("expected request to be allowed in CLOSED state")
	}

	// Record failures without reaching threshold
	cb.recordFailure()
	cb.recordFailure()
	if cb.State() != CircuitClosed {
		t.Error("expected CLOSED state after 2 failures (threshold is 3)")
	}

	// Third failure should open circuit
	cb.recordFailure()
	if cb.State() != CircuitOpen {
		t.Error("expected OPEN state after 3 failures")
	}

	// Requests should be rejected in OPEN state
	if cb.allowRequest() {
		t.Error("expected request to be rejected in OPEN state")
	}
}

func TestCircuitBreaker_OpenToHalfOpen(t *testing.T) {
	cb := NewCircuitBreaker(2, 50*time.Millisecond)

	cb.recordFailure()
	cb.recordFailure()
	if cb.State() != CircuitOpen {
		t.Error("expected OPEN state")
	}

	// Wait for reset timeout
	time.Sleep(60 * time.Millisecond)

	// Should be HALF_OPEN
	if cb.State() != CircuitHalfOpen {
		t.Errorf("expected HALF_OPEN state, got %v", cb.State())
	}
}

func TestCircuitBreaker_HalfOpenToClosed(t *testing.T) {
	cb := NewCircuitBreaker(2, 50*time.Millisecond)

	cb.recordFailure()
	cb.recordFailure()

	// Wait for reset timeout
	time.Sleep(60 * time.Millisecond)

	// First request transitions to HALF_OPEN and should pass
	if !cb.allowRequest() {
		t.Error("expected request to be allowed in HALF_OPEN state")
	}

	// Record success should transition back to CLOSED
	cb.recordSuccess()
	if cb.State() != CircuitClosed {
		t.Error("expected CLOSED state after success in HALF_OPEN")
	}
}

func TestCircuitBreaker_HalfOpenToOpenOnFailure(t *testing.T) {
	cb := NewCircuitBreaker(2, 50*time.Millisecond)

	cb.recordFailure()
	cb.recordFailure()

	time.Sleep(60 * time.Millisecond)

	// Request passes in HALF_OPEN
	if !cb.allowRequest() {
		t.Error("expected request to be allowed in HALF_OPEN")
	}

	// Failure in HALF_OPEN goes back to OPEN
	cb.recordFailure()
	if cb.State() != CircuitOpen {
		t.Error("expected OPEN state after failure in HALF_OPEN")
	}
}

func TestCircuitBreaker_HalfOpenSingleRequest(t *testing.T) {
	cb := NewCircuitBreaker(1, 50*time.Millisecond)

	cb.recordFailure()
	time.Sleep(60 * time.Millisecond)

	// First request in HALF_OPEN should pass
	if !cb.allowRequest() {
		t.Error("expected first request to pass in HALF_OPEN")
	}

	// Second request should be rejected (only 1 test request allowed)
	if cb.allowRequest() {
		t.Error("expected second request to be rejected in HALF_OPEN")
	}

	// Record success to close circuit
	cb.recordSuccess()
	if cb.State() != CircuitClosed {
		t.Error("expected CLOSED state after success")
	}
}

func TestCircuitBreaker_RecordSuccessResetsFailures(t *testing.T) {
	cb := NewCircuitBreaker(5, time.Minute)

	cb.recordFailure()
	cb.recordFailure()
	cb.recordFailure()
	cb.recordSuccess()

	if cb.State() != CircuitClosed {
		t.Error("expected CLOSED state after success resets failures")
	}

	// Should need 5 more failures to open
	for i := 0; i < 4; i++ {
		cb.recordFailure()
	}
	if cb.State() == CircuitOpen {
		t.Error("expected circuit still CLOSED after 4 failures (reset by success)")
	}

	cb.recordFailure()
	if cb.State() != CircuitOpen {
		t.Error("expected OPEN after 5 failures post-reset")
	}
}

func TestAgentSupervisor_DefaultPolicies(t *testing.T) {
	supervisor := NewAgentSupervisor()

	tests := []struct {
		agent      domain.AgentName
		maxRetries int
	}{
		{domain.AgentScheduler, 3},
		{domain.AgentCollector, 5},
		{domain.AgentInventory, 3},
		{domain.AgentDiagnostic, 2},
		{domain.AgentMarketing, 3},
		{domain.AgentAnalytics, 2},
	}

	for _, tt := range tests {
		t.Run(string(tt.agent), func(t *testing.T) {
			policy := supervisor.GetRetryPolicy(tt.agent)
			if policy.MaxRetries != tt.maxRetries {
				t.Errorf("expected %d max retries, got %d", tt.maxRetries, policy.MaxRetries)
			}
		})
	}
}

func TestAgentSupervisor_ShouldRetry(t *testing.T) {
	supervisor := NewAgentSupervisor()

	tests := []struct {
		name       string
		retryCount int
		maxRetries int
		want       bool
	}{
		{"below limit", 0, 3, true},
		{"at limit", 2, 3, true},
		{"exactly at max", 3, 3, false},
		{"above max", 5, 3, false},
		{"zero retries, zero max", 0, 0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			task := &domain.AgentTask{
				RetryCount: tt.retryCount,
				MaxRetries: tt.maxRetries,
			}
			got := supervisor.ShouldRetry(task)
			if got != tt.want {
				t.Errorf("ShouldRetry = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAgentSupervisor_NextRetryInterval(t *testing.T) {
	supervisor := NewAgentSupervisor()

	tests := []struct {
		name       string
		agent      domain.AgentName
		retryCount int
		minInterval int64 // minimum expected (before jitter)
	}{
		{"scheduler attempt 0", domain.AgentScheduler, 0, 2000},
		{"scheduler attempt 1", domain.AgentScheduler, 1, 4000},
		{"scheduler attempt 2", domain.AgentScheduler, 2, 8000},
		{"diagnostic attempt 0", domain.AgentDiagnostic, 0, 1000},
		{"diagnostic attempt 1", domain.AgentDiagnostic, 1, 1500},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			task := &domain.AgentTask{
				AgentName:  tt.agent,
				RetryCount: tt.retryCount,
				MaxRetries: 3,
			}
			interval := supervisor.NextRetryInterval(task)
			if interval.Interval < int64(float64(tt.minInterval)*0.9) {
				t.Errorf("interval too low: got %d, expected ~%d", interval.Interval, tt.minInterval)
			}
			if interval.Interval > int64(float64(tt.minInterval)*1.1)+100 {
				t.Errorf("interval too high: got %d, expected ~%d", interval.Interval, tt.minInterval)
			}
			if interval.Attempt != tt.retryCount+1 {
				t.Errorf("expected attempt %d, got %d", tt.retryCount+1, interval.Attempt)
			}
		})
	}
}

func TestAgentSupervisor_CanExecuteOpenCircuit(t *testing.T) {
	supervisor := NewAgentSupervisor()

	// Record enough failures to open circuit
	for i := 0; i < 6; i++ {
		supervisor.RecordFailure(nil, domain.AgentScheduler)
	}

	canExec, err := supervisor.CanExecute(nil, domain.AgentScheduler)
	if canExec {
		t.Error("expected CanExecute to return false when circuit is open")
	}
	if err != nil {
		// Error is expected
	}
}

func TestAgentSupervisor_CanExecuteClosedCircuit(t *testing.T) {
	supervisor := NewAgentSupervisor()
	supervisor.RecordSuccess(nil, domain.AgentScheduler)

	canExec, err := supervisor.CanExecute(nil, domain.AgentScheduler)
	if !canExec {
		t.Error("expected CanExecute to return true when circuit is closed")
	}
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestCircuitBreaker_ConcurrentAccess(t *testing.T) {
	cb := NewCircuitBreaker(5, time.Minute)

	done := make(chan bool)
	for i := 0; i < 10; i++ {
		go func() {
			cb.allowRequest()
			cb.recordFailure()
			cb.recordSuccess()
			cb.State()
			done <- true
		}()
	}

	for i := 0; i < 10; i++ {
		<-done
	}
}
