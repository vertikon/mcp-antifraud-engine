package orchestrators

import (
	"context"
)

// Orchestrator defines the contract for all orchestrators
type Orchestrator interface {
	Run(ctx context.Context, args map[string]interface{}) (interface{}, error)
}

// OrchestrationResult represents the result of an orchestration
type OrchestrationResult struct {
	Success bool
	Data    interface{}
	Error   error
	Steps   []OrchestrationStep
}

// OrchestrationStep represents a step in an orchestration
type OrchestrationStep struct {
	Name      string
	Status    string // "pending", "running", "completed", "failed"
	Error     error
	Duration  string
	Metadata  map[string]interface{}
}

// BaseOrchestrator provides common functionality for orchestrators
type BaseOrchestrator struct {
	ctx    context.Context
	steps  []OrchestrationStep
	result *OrchestrationResult
}

// NewBaseOrchestrator creates a new base orchestrator
func NewBaseOrchestrator(ctx context.Context) *BaseOrchestrator {
	return &BaseOrchestrator{
		ctx:    ctx,
		steps:  make([]OrchestrationStep, 0),
		result: &OrchestrationResult{Success: true, Steps: make([]OrchestrationStep, 0)},
	}
}

// AddStep adds a step to the orchestration
func (o *BaseOrchestrator) AddStep(name string) {
	step := OrchestrationStep{
		Name:     name,
		Status:   "pending",
		Metadata: make(map[string]interface{}),
	}
	o.steps = append(o.steps, step)
	o.result.Steps = append(o.result.Steps, step)
}

// UpdateStepStatus updates the status of a step
func (o *BaseOrchestrator) UpdateStepStatus(index int, status string, err error) {
	if index >= 0 && index < len(o.steps) {
		o.steps[index].Status = status
		o.steps[index].Error = err
		o.result.Steps[index].Status = status
		o.result.Steps[index].Error = err
	}
}

// Context returns the context
func (o *BaseOrchestrator) Context() context.Context {
	return o.ctx
}

// Result returns the orchestration result
func (o *BaseOrchestrator) Result() *OrchestrationResult {
	return o.result
}

