package policies

import (
	"context"
)

// Policy defines the contract for all policies
type Policy interface {
	Apply(ctx context.Context, data interface{}) error
}

// PolicyResult represents the result of applying a policy
type PolicyResult struct {
	Allowed  bool
	Reason   string
	Metadata map[string]interface{}
}

// BasePolicy provides common functionality for policies
type BasePolicy struct {
	ctx context.Context
}

// NewBasePolicy creates a new base policy
func NewBasePolicy(ctx context.Context) *BasePolicy {
	return &BasePolicy{
		ctx: ctx,
	}
}

// Context returns the context
func (p *BasePolicy) Context() context.Context {
	return p.ctx
}
