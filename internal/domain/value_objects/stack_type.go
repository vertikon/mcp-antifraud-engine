// Package value_objects provides domain value objects
package value_objects

import (
	"fmt"
)

// StackType represents the technology stack type for an MCP
type StackType string

const (
	// StackTypeGo represents a Go-based MCP
	StackTypeGo StackType = "go"

	// StackTypeTinyGo represents a TinyGo/WASM-based MCP
	StackTypeTinyGo StackType = "tinygo"

	// StackTypeRust represents a Rust/WASM-based MCP
	StackTypeRust StackType = "rust"

	// StackTypeWeb represents a Web/TypeScript-based MCP
	StackTypeWeb StackType = "web"

	// StackTypePremium represents a premium MCP template
	StackTypePremium StackType = "premium"
)

// IsValid checks if the stack type is valid
func (s StackType) IsValid() bool {
	switch s {
	case StackTypeGo, StackTypeTinyGo, StackTypeRust, StackTypeWeb, StackTypePremium:
		return true
	default:
		return false
	}
}

// String returns the string representation of the stack type
func (s StackType) String() string {
	return string(s)
}

// ParseStackType parses a string into a StackType
func ParseStackType(s string) (StackType, error) {
	st := StackType(s)
	if !st.IsValid() {
		return "", fmt.Errorf("invalid stack type: %s (valid types: go, tinygo, rust, web, premium)", s)
	}
	return st, nil
}

// MustParseStackType parses a string into a StackType or panics
func MustParseStackType(s string) StackType {
	st, err := ParseStackType(s)
	if err != nil {
		panic(err)
	}
	return st
}
