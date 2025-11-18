package policies

import (
	"context"
	"fmt"
	"time"
)

// AccessPolicyInput represents input for access policy
type AccessPolicyInput struct {
	UserID    string
	Resource  string
	Action    string
	Context   map[string]interface{}
}

// AccessPolicy implements access control policy
type AccessPolicy struct {
	*BasePolicy
	rules map[string][]string // resource -> allowed actions
}

// NewAccessPolicy creates a new access policy
func NewAccessPolicy(ctx context.Context) *AccessPolicy {
	rules := make(map[string][]string)
	// Default rules
	rules["mcp"] = []string{"read", "create", "update", "delete"}
	rules["project"] = []string{"read", "create", "update", "delete"}
	rules["template"] = []string{"read", "list"}
	
	return &AccessPolicy{
		BasePolicy: NewBasePolicy(ctx),
		rules:      rules,
	}
}

// Apply applies the access policy
func (p *AccessPolicy) Apply(ctx context.Context, data interface{}) error {
	input, ok := data.(*AccessPolicyInput)
	if !ok {
		return fmt.Errorf("invalid input type")
	}

	// Check if user has access
	allowedActions, exists := p.rules[input.Resource]
	if !exists {
		return fmt.Errorf("resource not found: %s", input.Resource)
	}

	// Check if action is allowed
	allowed := false
	for _, action := range allowedActions {
		if action == input.Action {
			allowed = true
			break
		}
	}

	if !allowed {
		return fmt.Errorf("action '%s' not allowed on resource '%s'", input.Action, input.Resource)
	}

	return nil
}

// SetRule sets an access rule
func (p *AccessPolicy) SetRule(resource string, actions []string) {
	p.rules[resource] = actions
}

// GetRule gets access rules for a resource
func (p *AccessPolicy) GetRule(resource string) []string {
	return p.rules[resource]
}

