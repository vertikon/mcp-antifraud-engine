package policies

import (
	"context"
	"fmt"
	"math"
)

// AIRoutingPolicyInput represents input for AI routing policy
type AIRoutingPolicyInput struct {
	RequestType string
	Provider    string
	Model       string
	Complexity  int
	Priority    string
	Metadata    map[string]interface{}
}

// AIRoutingPolicy implements AI model routing decisions
type AIRoutingPolicy struct {
	*BasePolicy
	routingRules map[string]RoutingRule
}

// RoutingRule represents a routing rule
type RoutingRule struct {
	Provider    string
	Model       string
	Conditions  map[string]interface{}
	Priority    int
}

// NewAIRoutingPolicy creates a new AI routing policy
func NewAIRoutingPolicy(ctx context.Context) *AIRoutingPolicy {
	rules := make(map[string]RoutingRule)
	// Default routing rules
	rules["simple"] = RoutingRule{
		Provider:   "openai",
		Model:      "gpt-3.5-turbo",
		Conditions: map[string]interface{}{"complexity": "< 5"},
		Priority:   1,
	}
	rules["complex"] = RoutingRule{
		Provider:   "openai",
		Model:      "gpt-4",
		Conditions: map[string]interface{}{"complexity": ">= 5"},
		Priority:   2,
	}
	rules["code"] = RoutingRule{
		Provider:   "openai",
		Model:      "gpt-4-turbo",
		Conditions: map[string]interface{}{"type": "code"},
		Priority:   3,
	}
	
	return &AIRoutingPolicy{
		BasePolicy:   NewBasePolicy(ctx),
		routingRules: rules,
	}
}

// Apply applies the AI routing policy
func (p *AIRoutingPolicy) Apply(ctx context.Context, data interface{}) error {
	input, ok := data.(*AIRoutingPolicyInput)
	if !ok {
		return fmt.Errorf("invalid input type")
	}

	// Select best route based on input
	route := p.selectRoute(input)
	if route == nil {
		return fmt.Errorf("no route found for request type: %s", input.RequestType)
	}

	// Update input with selected route
	input.Provider = route.Provider
	input.Model = route.Model

	return nil
}

// selectRoute selects the best route for the input
func (p *AIRoutingPolicy) selectRoute(input *AIRoutingPolicyInput) *RoutingRule {
	var bestRoute *RoutingRule
	bestPriority := math.MaxInt

	for _, rule := range p.routingRules {
		if p.matchesRule(input, rule) {
			if rule.Priority < bestPriority {
				bestPriority = rule.Priority
				bestRoute = &rule
			}
		}
	}

	return bestRoute
}

// matchesRule checks if input matches a routing rule
func (p *AIRoutingPolicy) matchesRule(input *AIRoutingPolicyInput, rule RoutingRule) bool {
	for key, condition := range rule.Conditions {
		switch key {
		case "complexity":
			condStr, ok := condition.(string)
			if ok {
				if condStr == ">= 5" && input.Complexity >= 5 {
					return true
				}
				if condStr == "< 5" && input.Complexity < 5 {
					return true
				}
			}
		case "type":
			if condition == input.RequestType {
				return true
			}
		}
	}
	return false
}

// SetRule sets a routing rule
func (p *AIRoutingPolicy) SetRule(name string, rule RoutingRule) {
	p.routingRules[name] = rule
}

// GetRule gets a routing rule
func (p *AIRoutingPolicy) GetRule(name string) (RoutingRule, bool) {
	rule, exists := p.routingRules[name]
	return rule, exists
}

