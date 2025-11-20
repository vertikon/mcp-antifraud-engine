// Package mcp provides core MCP types and utilities
package mcp

import (
	"encoding/json"
	"fmt"
	"time"
)

// MCPConfig represents the configuration for an MCP server
type MCPConfig struct {
	Name        string            `json:"name" yaml:"name"`
	Version     string            `json:"version" yaml:"version"`
	Description string            `json:"description,omitempty" yaml:"description,omitempty"`
	Protocol    string            `json:"protocol" yaml:"protocol"`
	Transport   string            `json:"transport" yaml:"transport"` // "stdio" or "sse"
	Port        int               `json:"port,omitempty" yaml:"port,omitempty"`
	Host        string            `json:"host,omitempty" yaml:"host,omitempty"`
	Headers     map[string]string `json:"headers,omitempty" yaml:"headers,omitempty"`
	MaxWorkers  int               `json:"max_workers" yaml:"max_workers"`
	Timeout     time.Duration     `json:"timeout" yaml:"timeout"`
	EnableAuth  bool              `json:"enable_auth" yaml:"enable_auth"`
	AuthToken   string            `json:"auth_token,omitempty" yaml:"auth_token,omitempty"`
	Metadata    *MCPMetadata      `json:"metadata,omitempty" yaml:"metadata,omitempty"`
}

// MCPMetadata represents metadata about an MCP server
type MCPMetadata struct {
	Author        string            `json:"author,omitempty" yaml:"author,omitempty"`
	License       string            `json:"license,omitempty" yaml:"license,omitempty"`
	Homepage      string            `json:"homepage,omitempty" yaml:"homepage,omitempty"`
	Repository    string            `json:"repository,omitempty" yaml:"repository,omitempty"`
	Tags          []string          `json:"tags,omitempty" yaml:"tags,omitempty"`
	Dependencies  []string          `json:"dependencies,omitempty" yaml:"dependencies,omitempty"`
	Capabilities  []string          `json:"capabilities,omitempty" yaml:"capabilities,omitempty"`
	CreatedAt     time.Time         `json:"created_at,omitempty" yaml:"created_at,omitempty"`
	UpdatedAt     time.Time         `json:"updated_at,omitempty" yaml:"updated_at,omitempty"`
	ExtraMetadata map[string]string  `json:"extra_metadata,omitempty" yaml:"extra_metadata,omitempty"`
}

// MCPInfo represents basic information about an MCP server
type MCPInfo struct {
	Name        string `json:"name"`
	Version     string `json:"version"`
	Description string `json:"description,omitempty"`
	Protocol    string `json:"protocol"`
	Transport   string `json:"transport"`
}

// Validate validates the MCP configuration
func (c *MCPConfig) Validate() error {
	if c.Name == "" {
		return fmt.Errorf("MCP name is required")
	}
	if c.Version == "" {
		return fmt.Errorf("MCP version is required")
	}
	if c.Protocol == "" {
		return fmt.Errorf("MCP protocol is required")
	}
	if c.Transport == "" {
		return fmt.Errorf("MCP transport is required")
	}
	if c.Transport != "stdio" && c.Transport != "sse" {
		return fmt.Errorf("invalid transport: %s (must be 'stdio' or 'sse')", c.Transport)
	}
	if c.Transport == "sse" && c.Port <= 0 {
		return fmt.Errorf("port is required for SSE transport")
	}
	if c.MaxWorkers <= 0 {
		return fmt.Errorf("max_workers must be greater than 0")
	}
	if c.Timeout <= 0 {
		return fmt.Errorf("timeout must be greater than 0")
	}
	if c.EnableAuth && c.AuthToken == "" {
		return fmt.Errorf("auth_token is required when enable_auth is true")
	}
	return nil
}

// Clone creates a deep copy of the MCPConfig
func (c *MCPConfig) Clone() *MCPConfig {
	if c == nil {
		return nil
	}

	clone := &MCPConfig{
		Name:        c.Name,
		Version:     c.Version,
		Description: c.Description,
		Protocol:    c.Protocol,
		Transport:   c.Transport,
		Port:        c.Port,
		Host:        c.Host,
		MaxWorkers:  c.MaxWorkers,
		Timeout:     c.Timeout,
		EnableAuth:  c.EnableAuth,
		AuthToken:   c.AuthToken,
	}

	if c.Headers != nil {
		clone.Headers = make(map[string]string)
		for k, v := range c.Headers {
			clone.Headers[k] = v
		}
	}

	if c.Metadata != nil {
		clone.Metadata = c.Metadata.Clone()
	}

	return clone
}

// Clone creates a deep copy of the MCPMetadata
func (m *MCPMetadata) Clone() *MCPMetadata {
	if m == nil {
		return nil
	}

	clone := &MCPMetadata{
		Author:       m.Author,
		License:      m.License,
		Homepage:     m.Homepage,
		Repository:   m.Repository,
		CreatedAt:    m.CreatedAt,
		UpdatedAt:    m.UpdatedAt,
	}

	if m.Tags != nil {
		clone.Tags = make([]string, len(m.Tags))
		copy(clone.Tags, m.Tags)
	}

	if m.Dependencies != nil {
		clone.Dependencies = make([]string, len(m.Dependencies))
		copy(clone.Dependencies, m.Dependencies)
	}

	if m.Capabilities != nil {
		clone.Capabilities = make([]string, len(m.Capabilities))
		copy(clone.Capabilities, m.Capabilities)
	}

	if m.ExtraMetadata != nil {
		clone.ExtraMetadata = make(map[string]string)
		for k, v := range m.ExtraMetadata {
			clone.ExtraMetadata[k] = v
		}
	}

	return clone
}

// ToJSON converts the MCPConfig to JSON
func (c *MCPConfig) ToJSON() ([]byte, error) {
	return json.MarshalIndent(c, "", "  ")
}

// SetDefaults sets default values for the MCPConfig
func (c *MCPConfig) SetDefaults() {
	if c.Protocol == "" {
		c.Protocol = "2024-11-05"
	}
	if c.Transport == "" {
		c.Transport = "stdio"
	}
	if c.MaxWorkers == 0 {
		c.MaxWorkers = 10
	}
	if c.Timeout == 0 {
		c.Timeout = 30 * time.Second
	}
	if c.Host == "" && c.Transport == "sse" {
		c.Host = "localhost"
	}
}

// String returns a string representation of the MCPConfig
func (c *MCPConfig) String() string {
	return fmt.Sprintf("MCPConfig{Name: %s, Version: %s, Protocol: %s, Transport: %s}",
		c.Name, c.Version, c.Protocol, c.Transport)
}

// DefaultConfig returns a default MCP configuration
func DefaultConfig() *MCPConfig {
	return &MCPConfig{
		Name:        "mcp-server",
		Version:     "1.0.0",
		Protocol:    "2024-11-05",
		Transport:   "stdio",
		MaxWorkers:  10,
		Timeout:     30 * time.Second,
		EnableAuth:  false,
		Metadata: &MCPMetadata{
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
	}
}
