package policies

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// ThrottlingPolicyInput represents input for throttling policy
type ThrottlingPolicyInput struct {
	UserID    string
	Operation string
	Count     int
}

// ThrottlingPolicy implements rate limiting and throttling
type ThrottlingPolicy struct {
	*BasePolicy
	limits          map[string]ThrottleLimit
	counters        map[string]*ThrottleCounter
	mu              sync.RWMutex
	cleanupInterval time.Duration
}

// ThrottleLimit represents a throttle limit
type ThrottleLimit struct {
	MaxRequests int
	Window      time.Duration
}

// ThrottleCounter tracks request counts
type ThrottleCounter struct {
	Count       int
	WindowStart time.Time
	ResetAt     time.Time
}

// NewThrottlingPolicy creates a new throttling policy
func NewThrottlingPolicy(ctx context.Context) *ThrottlingPolicy {
	limits := make(map[string]ThrottleLimit)
	// Default limits
	limits["default"] = ThrottleLimit{
		MaxRequests: 100,
		Window:      1 * time.Minute,
	}
	limits["ai"] = ThrottleLimit{
		MaxRequests: 50,
		Window:      1 * time.Minute,
	}
	limits["generation"] = ThrottleLimit{
		MaxRequests: 10,
		Window:      1 * time.Minute,
	}

	policy := &ThrottlingPolicy{
		BasePolicy:      NewBasePolicy(ctx),
		limits:          limits,
		counters:        make(map[string]*ThrottleCounter),
		cleanupInterval: 5 * time.Minute,
	}

	// Start cleanup goroutine
	go policy.cleanup()

	return policy
}

// Apply applies the throttling policy
func (p *ThrottlingPolicy) Apply(ctx context.Context, data interface{}) error {
	input, ok := data.(*ThrottlingPolicyInput)
	if !ok {
		return fmt.Errorf("invalid input type")
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	// Get limit for operation
	limit, exists := p.limits[input.Operation]
	if !exists {
		limit = p.limits["default"]
	}

	// Get or create counter
	key := fmt.Sprintf("%s:%s", input.UserID, input.Operation)
	counter, exists := p.counters[key]
	if !exists || time.Now().After(counter.ResetAt) {
		counter = &ThrottleCounter{
			Count:       0,
			WindowStart: time.Now(),
			ResetAt:     time.Now().Add(limit.Window),
		}
		p.counters[key] = counter
	}

	// Check limit
	if counter.Count >= limit.MaxRequests {
		return fmt.Errorf("throttle limit exceeded: %d requests in %v", limit.MaxRequests, limit.Window)
	}

	// Increment counter
	counter.Count++

	return nil
}

// SetLimit sets a throttle limit for an operation
func (p *ThrottlingPolicy) SetLimit(operation string, limit ThrottleLimit) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.limits[operation] = limit
}

// GetLimit gets throttle limit for an operation
func (p *ThrottlingPolicy) GetLimit(operation string) ThrottleLimit {
	p.mu.RLock()
	defer p.mu.RUnlock()

	limit, exists := p.limits[operation]
	if !exists {
		return p.limits["default"]
	}
	return limit
}

// cleanup removes expired counters
func (p *ThrottlingPolicy) cleanup() {
	ticker := time.NewTicker(p.cleanupInterval)
	defer ticker.Stop()

	for {
		select {
		case <-p.Context().Done():
			return
		case <-ticker.C:
			p.mu.Lock()
			now := time.Now()
			for key, counter := range p.counters {
				if now.After(counter.ResetAt) {
					delete(p.counters, key)
				}
			}
			p.mu.Unlock()
		}
	}
}
