package policies

import (
	"context"
	"fmt"
)

// ValidationPolicyInput represents input for validation policy
type ValidationPolicyInput struct {
	Data      interface{}
	Schema    map[string]interface{}
	Strict    bool
}

// ValidationPolicy implements validation rules for application data
type ValidationPolicy struct {
	*BasePolicy
	rules map[string]ValidationRule
}

// ValidationRule represents a validation rule
type ValidationRule struct {
	Required bool
	Type     string
	Min      interface{}
	Max      interface{}
	Pattern  string
}

// NewValidationPolicy creates a new validation policy
func NewValidationPolicy(ctx context.Context) *ValidationPolicy {
	rules := make(map[string]ValidationRule)
	// Default rules
	rules["name"] = ValidationRule{
		Required: true,
		Type:     "string",
		Min:      1,
		Max:      100,
	}
	rules["description"] = ValidationRule{
		Required: false,
		Type:     "string",
		Max:      1000,
	}
	
	return &ValidationPolicy{
		BasePolicy: NewBasePolicy(ctx),
		rules:      rules,
	}
}

// Apply applies the validation policy
func (p *ValidationPolicy) Apply(ctx context.Context, data interface{}) error {
	input, ok := data.(*ValidationPolicyInput)
	if !ok {
		return fmt.Errorf("invalid input type")
	}

	// Validate against schema if provided
	if input.Schema != nil {
		return p.validateAgainstSchema(input.Data, input.Schema, input.Strict)
	}

	// Validate against rules
	return p.validateAgainstRules(input.Data, input.Strict)
}

// validateAgainstSchema validates data against a schema
func (p *ValidationPolicy) validateAgainstSchema(data interface{}, schema map[string]interface{}, strict bool) error {
	// In a real implementation, this would use JSON Schema or similar
	// For now, basic validation
	dataMap, ok := data.(map[string]interface{})
	if !ok {
		return fmt.Errorf("data must be a map")
	}

	for key, rule := range schema {
		ruleMap, ok := rule.(map[string]interface{})
		if !ok {
			continue
		}

		value, exists := dataMap[key]
		required, _ := ruleMap["required"].(bool)

		if required && !exists {
			return fmt.Errorf("required field missing: %s", key)
		}

		if exists && strict {
			expectedType, _ := ruleMap["type"].(string)
			if err := p.validateType(value, expectedType); err != nil {
				return fmt.Errorf("field %s: %w", key, err)
			}
		}
	}

	return nil
}

// validateAgainstRules validates data against rules
func (p *ValidationPolicy) validateAgainstRules(data interface{}, strict bool) error {
	dataMap, ok := data.(map[string]interface{})
	if !ok {
		return nil
	}

	for key, rule := range p.rules {
		value, exists := dataMap[key]

		if rule.Required && !exists {
			return fmt.Errorf("required field missing: %s", key)
		}

		if exists && strict {
			if err := p.validateType(value, rule.Type); err != nil {
				return fmt.Errorf("field %s: %w", key, err)
			}
		}
	}

	return nil
}

// validateType validates the type of a value
func (p *ValidationPolicy) validateType(value interface{}, expectedType string) error {
	switch expectedType {
	case "string":
		if _, ok := value.(string); !ok {
			return fmt.Errorf("expected string, got %T", value)
		}
	case "int":
		if _, ok := value.(int); !ok {
			return fmt.Errorf("expected int, got %T", value)
		}
	case "float64":
		if _, ok := value.(float64); !ok {
			return fmt.Errorf("expected float64, got %T", value)
		}
	case "bool":
		if _, ok := value.(bool); !ok {
			return fmt.Errorf("expected bool, got %T", value)
		}
	}
	return nil
}

// SetRule sets a validation rule
func (p *ValidationPolicy) SetRule(field string, rule ValidationRule) {
	p.rules[field] = rule
}

// GetRule gets a validation rule
func (p *ValidationPolicy) GetRule(field string) (ValidationRule, bool) {
	rule, exists := p.rules[field]
	return rule, exists
}

