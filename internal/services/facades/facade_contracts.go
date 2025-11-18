package facades

import (
	"context"
)

// Facade defines the contract for all facades
type Facade interface {
	Execute(ctx context.Context, operation string, params map[string]interface{}) (interface{}, error)
}

// FacadeResult represents the result of a facade operation
type FacadeResult struct {
	Success bool
	Data    interface{}
	Error   error
}

// BaseFacade provides common functionality for facades
type BaseFacade struct {
	ctx context.Context
}

// NewBaseFacade creates a new base facade
func NewBaseFacade(ctx context.Context) *BaseFacade {
	return &BaseFacade{
		ctx: ctx,
	}
}

// Context returns the context
func (f *BaseFacade) Context() context.Context {
	return f.ctx
}

