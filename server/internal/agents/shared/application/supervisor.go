package application

import (
	"math"
	"math/rand"
	"sync"
	"time"

	"github.com/Lenstack/revenue_clinical_os/internal/agents/shared/domain"
)

// CircuitState represents the state of a circuit breaker.
type CircuitState int

const (
	CircuitClosed   CircuitState = iota // Normal operation
	CircuitOpen                         // Rejecting requests
	CircuitHalfOpen                     // Testing recovery
)

// CircuitBreaker implements the circuit breaker pattern per agent.
type CircuitBreaker struct {
	mu               sync.RWMutex
	state            CircuitState
	failureCount     int
	failureThreshold int
	resetTimeout     time.Duration
	lastFailureAt    time.Time
	halfOpenDone     chan struct{} // blocks concurrent requests during half-open test
}

// NewCircuitBreaker creates a new circuit breaker with the given parameters.
func NewCircuitBreaker(failureThreshold int, resetTimeout time.Duration) *CircuitBreaker {
	return &CircuitBreaker{
		state:            CircuitClosed,
		failureThreshold: failureThreshold,
		resetTimeout:     resetTimeout,
		halfOpenDone:     make(chan struct{}, 1),
	}
}

// State returns the current circuit breaker state.
func (cb *CircuitBreaker) State() CircuitState {
	cb.mu.RLock()
	defer cb.mu.RUnlock()

	// Check if it's time to transition from OPEN to HALF_OPEN
	if cb.state == CircuitOpen && time.Since(cb.lastFailureAt) >= cb.resetTimeout {
		// Allow transition to half-open (deferred to allow method)
		return CircuitHalfOpen
	}
	return cb.state
}

// allowRequest checks if a request should be allowed through.
func (cb *CircuitBreaker) allowRequest() bool {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	switch cb.state {
	case CircuitClosed:
		return true
	case CircuitOpen:
		// Check if reset timeout has elapsed
		if time.Since(cb.lastFailureAt) >= cb.resetTimeout {
			cb.state = CircuitHalfOpen
			// Also try to acquire the half-open slot for this request
			select {
			case cb.halfOpenDone <- struct{}{}:
				return true
			default:
				// Should not happen: we just transitioned to HALF_OPEN and channel is empty
				return true
			}
		}
		return false
	case CircuitHalfOpen:
		// In half-open, only allow one request to pass through
		select {
		case cb.halfOpenDone <- struct{}{}:
			return true
		default:
			return false
		}
	default:
		return false
	}
}

// recordSuccess records a successful execution.
func (cb *CircuitBreaker) recordSuccess() {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	cb.failureCount = 0
	if cb.state == CircuitHalfOpen {
		cb.state = CircuitClosed
		// Clear the half-open channel
		select {
		case <-cb.halfOpenDone:
		default:
		}
	}
}

// recordFailure records a failed execution.
func (cb *CircuitBreaker) recordFailure() {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	cb.failureCount++
	cb.lastFailureAt = time.Now()

	if cb.state == CircuitHalfOpen {
		cb.state = CircuitOpen
		select {
		case <-cb.halfOpenDone:
		default:
		}
		return
	}

	if cb.failureCount >= cb.failureThreshold {
		cb.state = CircuitOpen
	}
}

// AgentSupervisor manages circuit breakers and retry policies per agent.
type AgentSupervisor struct {
	mu              sync.RWMutex
	circuitBreakers map[domain.AgentName]*CircuitBreaker
	retryPolicies   map[domain.AgentName]domain.RetryPolicy
}

// NewAgentSupervisor creates a new AgentSupervisor with default policies.
func NewAgentSupervisor() *AgentSupervisor {
	return &AgentSupervisor{
		circuitBreakers: make(map[domain.AgentName]*CircuitBreaker),
		retryPolicies:   defaultRetryPolicies(),
	}
}

// Default retry policies as defined in Spec §6.3.
func defaultRetryPolicies() map[domain.AgentName]domain.RetryPolicy {
	return map[domain.AgentName]domain.RetryPolicy{
		domain.AgentScheduler: {
			MaxRetries:      3,
			InitialInterval: 2000, // 2 seconds
			Multiplier:      2.0,
			MaxInterval:     30000, // 30 seconds
		},
		domain.AgentCollector: {
			MaxRetries:      5,
			InitialInterval: 60000, // 1 minute
			Multiplier:      3.0,
			MaxInterval:     1800000, // 30 minutes
		},
		domain.AgentInventory: {
			MaxRetries:      3,
			InitialInterval: 300000, // 5 minutes
			Multiplier:      2.0,
			MaxInterval:     1200000, // 20 minutes
		},
		domain.AgentDiagnostic: {
			MaxRetries:      2,
			InitialInterval: 1000, // 1 second
			Multiplier:      1.5,
			MaxInterval:     2000, // 2 seconds
		},
		domain.AgentMarketing: {
			MaxRetries:      3,
			InitialInterval: 3600000, // 1 hour
			Multiplier:      2.0,
			MaxInterval:     14400000, // 4 hours
		},
		domain.AgentAnalytics: {
			MaxRetries:      2,
			InitialInterval: 30000, // 30 seconds
			Multiplier:      2.0,
			MaxInterval:     60000, // 60 seconds
		},
	}
}

// getOrCreateCircuitBreaker lazily creates a circuit breaker for an agent.
func (s *AgentSupervisor) getOrCreateCircuitBreaker(agentName domain.AgentName) *CircuitBreaker {
	s.mu.Lock()
	defer s.mu.Unlock()

	cb, ok := s.circuitBreakers[agentName]
	if !ok {
		cb = NewCircuitBreaker(5, 2*time.Minute) // default: 5 failures, 2min reset
		s.circuitBreakers[agentName] = cb
	}
	return cb
}

// CanExecute checks if the agent can execute tasks.
func (s *AgentSupervisor) CanExecute(ctx interface{}, agentName domain.AgentName) (bool, error) {
	cb := s.getOrCreateCircuitBreaker(agentName)
	if !cb.allowRequest() {
		return false, domain.ErrCircuitOpen
	}
	return true, nil
}

// RecordSuccess records a successful execution.
func (s *AgentSupervisor) RecordSuccess(ctx interface{}, agentName domain.AgentName) {
	cb := s.getOrCreateCircuitBreaker(agentName)
	cb.recordSuccess()
}

// RecordFailure records a failed execution.
func (s *AgentSupervisor) RecordFailure(ctx interface{}, agentName domain.AgentName) {
	cb := s.getOrCreateCircuitBreaker(agentName)
	cb.recordFailure()
}

// GetRetryPolicy returns the retry policy for an agent.
func (s *AgentSupervisor) GetRetryPolicy(agentName domain.AgentName) domain.RetryPolicy {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if policy, ok := s.retryPolicies[agentName]; ok {
		return policy
	}
	// Default policy
	return domain.RetryPolicy{
		MaxRetries:      3,
		InitialInterval: 1000,
		Multiplier:      2.0,
		MaxInterval:     30000,
	}
}

// ShouldRetry determines if a task should be retried.
func (s *AgentSupervisor) ShouldRetry(task *domain.AgentTask) bool {
	return task.RetryCount < task.MaxRetries
}

// NextRetryInterval calculates the next retry interval with exponential backoff and jitter.
func (s *AgentSupervisor) NextRetryInterval(task *domain.AgentTask) domain.RetryInterval {
	policy := s.GetRetryPolicy(task.AgentName)

	// Calculate exponential backoff: initial * multiplier^attempt
	interval := float64(policy.InitialInterval) * math.Pow(policy.Multiplier, float64(task.RetryCount))

	// Add jitter (±10%)
	jitter := interval * 0.1 * (rand.Float64()*2 - 1)
	interval += jitter

	// Cap at MaxInterval if set
	if policy.MaxInterval > 0 && interval > float64(policy.MaxInterval) {
		interval = float64(policy.MaxInterval)
	}

	return domain.RetryInterval{
		Interval: int64(interval),
		Attempt:  task.RetryCount + 1,
	}
}
