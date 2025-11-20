// Package glm provides GLM-4.6 client types and interfaces
package glm

import (
	"context"
	"time"
)

// GLMClient provides GLM-4.6 API operations
type GLMClient interface {
	// Chat generates a chat completion
	Chat(ctx context.Context, messages []*Message, options *ChatOptions) (*ChatResponse, error)

	// ChatStream generates a streaming chat completion
	ChatStream(ctx context.Context, messages []*Message, options *ChatOptions) (<-chan *ChatChunk, error)

	// Embed generates embeddings for text
	Embed(ctx context.Context, texts []string) ([][]float64, error)

	// IsConnected returns whether the client is connected
	IsConnected() bool
}

// Message represents a chat message
type Message struct {
	Role    string `json:"role"` // "user", "assistant", "system"
	Content string `json:"content"`
}

// ChatOptions represents chat completion options
type ChatOptions struct {
	Model       string  `json:"model"`       // "glm-4", "glm-4-plus", etc.
	Temperature float64 `json:"temperature"` // 0.0 to 1.0
	MaxTokens   int     `json:"max_tokens"`
	TopP        float64 `json:"top_p"`
	Stream      bool    `json:"stream"`
}

// ChatResponse represents a chat completion response
type ChatResponse struct {
	ID      string    `json:"id"`
	Model   string    `json:"model"`
	Choices []Choice  `json:"choices"`
	Usage   Usage     `json:"usage"`
	Created time.Time `json:"created"`
}

// Choice represents a completion choice
type Choice struct {
	Index        int     `json:"index"`
	Message      Message `json:"message"`
	FinishReason string  `json:"finish_reason"`
}

// Usage represents token usage
type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// ChatChunk represents a streaming chat chunk
type ChatChunk struct {
	ID      string `json:"id"`
	Model   string `json:"model"`
	Choices []struct {
		Delta struct {
			Content string `json:"content"`
		} `json:"delta"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
}
