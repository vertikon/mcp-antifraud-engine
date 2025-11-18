package usecases

import (
	"context"
)

// UseCase defines the contract for all use cases
type UseCase interface {
	Execute(ctx context.Context, input interface{}) (interface{}, error)
}

// UseCaseInput represents input for a use case
type UseCaseInput interface {
	Validate() error
}

// UseCaseOutput represents output from a use case
type UseCaseOutput interface {
	IsSuccess() bool
	GetError() error
}

// BaseUseCase provides common functionality for use cases
type BaseUseCase struct {
	ctx context.Context
}

// NewBaseUseCase creates a new base use case
func NewBaseUseCase(ctx context.Context) *BaseUseCase {
	return &BaseUseCase{
		ctx: ctx,
	}
}

// Context returns the context
func (uc *BaseUseCase) Context() context.Context {
	return uc.ctx
}

