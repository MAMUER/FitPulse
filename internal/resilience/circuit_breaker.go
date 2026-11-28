// Пакет resilience — повторные попытки и размыкатель цепи.
package resilience

import (
	"errors"
	"github.com/MAMUER/project/internal/sanitize"
	"sync"
	"time"

	"go.uber.org/zap"
)

type CircuitBreakerState int

const (
	StateClosed CircuitBreakerState = iota
	StateOpen
	StateHalfOpen
)

func (s CircuitBreakerState) String() string {
	switch s {
	case StateClosed:
		return "closed"
	case StateOpen:
		return "open"
	case StateHalfOpen:
		return "half-open"
	}
	return "unknown"
}

type CircuitBreaker struct {
	mu sync.RWMutex

	name            string
	state           CircuitBreakerState
	failureCount    int
	successCount    int
	lastFailureTime time.Time

	config Config
}

type Config struct {
	FailureThreshold      int
	SuccessThreshold      int
	Timeout               time.Duration
	MaxRequestsInHalfOpen int
}

func DefaultConfig() Config {
	return Config{
		FailureThreshold:      5,
		SuccessThreshold:      3,
		Timeout:               30 * time.Second,
		MaxRequestsInHalfOpen: 1,
	}
}

func NewCircuitBreaker(name string, config Config) *CircuitBreaker {
	return &CircuitBreaker{
		name:   name,
		state:  StateClosed,
		config: config,
	}
}

func (cb *CircuitBreaker) State() CircuitBreakerState {
	cb.mu.RLock()
	defer cb.mu.RUnlock()
	return cb.state
}

func (cb *CircuitBreaker) Execute(fn func() error) error {
	if !cb.allowRequest() {
		return ErrCircuitOpen
	}

	err := fn()
	cb.recordResult(err)
	return err
}

func (cb *CircuitBreaker) allowRequest() bool {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	state := cb.state

	switch state {
	case StateClosed:
		return true
	case StateOpen:
		if cb.isTimeoutExpiredUnlocked() {
			cb.setState(StateHalfOpen)
			return true
		}
		return false
	case StateHalfOpen:
		return cb.successCount < cb.config.SuccessThreshold
	}
	return false
}

func (cb *CircuitBreaker) isTimeoutExpiredUnlocked() bool {
	return time.Since(cb.lastFailureTime) >= cb.config.Timeout
}

func (cb *CircuitBreaker) recordResult(err error) {
	if err != nil {
		cb.recordFailure()
	} else {
		cb.recordSuccess()
	}
}

func (cb *CircuitBreaker) recordFailure() {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	cb.failureCount++
	cb.lastFailureTime = time.Now()

	if cb.state == StateHalfOpen {
		cb.setState(StateOpen)
		return
	}

	if cb.failureCount >= cb.config.FailureThreshold {
		cb.setState(StateOpen)
	}
}

func (cb *CircuitBreaker) recordSuccess() {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	if cb.state == StateHalfOpen {
		cb.successCount++
		if cb.successCount >= cb.config.SuccessThreshold {
			cb.setState(StateClosed)
		}
		return
	}

	cb.failureCount = 0
}

func (cb *CircuitBreaker) setState(state CircuitBreakerState) {
	cb.state = state
	switch state {
	case StateClosed:
		cb.failureCount = 0
		cb.successCount = 0
	case StateOpen:
		cb.successCount = 0
	}
}

var ErrCircuitOpen = errors.New("circuit breaker is open")

func WithCircuitBreaker(name string, config Config, fn func() error) error {
	cb := NewCircuitBreaker(name, config)
	return cb.Execute(fn)
}

type Logger interface {
	Warn(msg string, fields ...zap.Field)
	Info(msg string, fields ...zap.Field)
}

type LoggingCircuitBreaker struct {
	cb  *CircuitBreaker
	log Logger
}

func NewLoggingCircuitBreaker(name string, config Config, log Logger) *LoggingCircuitBreaker {
	return &LoggingCircuitBreaker{
		cb:  NewCircuitBreaker(name, config),
		log: log,
	}
}

func (lcb *LoggingCircuitBreaker) Execute(fn func() error) error {
	state := lcb.cb.State()
	if state == StateOpen {
		lcb.log.Warn("circuit breaker open, request rejected",
			zap.String("name", sanitize.LogString(lcb.cb.name)),
			zap.String("state", sanitize.LogString(state.String())),
		)
		return ErrCircuitOpen
	}

	err := lcb.cb.Execute(fn)
	if err != nil {
		lcb.log.Warn("circuit breaker recorded failure",
			zap.String("name", sanitize.LogString(lcb.cb.name)),
			zap.Error(err),
			zap.String("state", sanitize.LogString(lcb.cb.State().String())),
		)
	} else if lcb.cb.State() == StateClosed && state == StateHalfOpen {
		lcb.log.Info("circuit breaker closed",
			zap.String("name", sanitize.LogString(lcb.cb.name)),
		)
	}

	return err
}

func (lcb *LoggingCircuitBreaker) State() CircuitBreakerState {
	return lcb.cb.State()
}
