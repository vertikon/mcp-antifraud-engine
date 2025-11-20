package services

import (
	"context"
	"fmt"

	"github.com/vertikon/mcp-hulk/internal/application/dtos"
	"github.com/vertikon/mcp-hulk/internal/infrastructure/llm"
	"github.com/vertikon/mcp-hulk/pkg/logger"
	"go.uber.org/zap"
)

// AIAppService provides application-level AI services
type AIAppService struct {
	llmClient llm.LLMClient
	logger    *zap.Logger
}

// NewAIAppService creates a new AI app service
func NewAIAppService(llmClient llm.LLMClient) *AIAppService {
	return &AIAppService{
		llmClient: llmClient,
		logger:    logger.Get(),
	}
}

// Chat performs a chat completion
func (s *AIAppService) Chat(ctx context.Context, req *dtos.ChatRequest) (*dtos.ChatResponse, error) {
	if req.Message == "" {
		return nil, fmt.Errorf("message is required")
	}

	// Set default model if not provided
	model := req.Model
	if model == "" {
		model = "gpt-3.5-turbo"
	}

	s.logger.Info("Chat request",
		zap.String("model", model),
		zap.Int("context_length", len(req.Context)),
	)

	// Build messages
	messages := []*llm.Message{
		{
			Role:    "user",
			Content: req.Message,
		},
	}

	// Add context if provided
	if len(req.Context) > 0 {
		contextMsg := "Context:\n"
		for i, ctx := range req.Context {
			contextMsg += fmt.Sprintf("%d. %s\n", i+1, ctx)
		}
		messages = append([]*llm.Message{
			{
				Role:    "system",
				Content: contextMsg,
			},
		}, messages...)
	}

	// Build completion options
	options := &llm.CompletionOptions{
		Model:       model,
		Temperature: req.Temperature,
		MaxTokens:   1000,
	}

	if req.Temperature == 0 {
		options.Temperature = 0.7 // default
	}

	// Call LLM client
	completion, err := s.llmClient.Chat(ctx, messages, options)
	if err != nil {
		s.logger.Error("Chat completion failed",
			zap.String("model", model),
			zap.Error(err),
		)
		return nil, fmt.Errorf("chat completion failed: %w", err)
	}

	// Build response
	response := &dtos.ChatResponse{
		Response: completion.Text,
		Model:    completion.Model,
		Tokens:   0,
		Metadata: make(map[string]interface{}),
	}

	// Add token usage if available
	if completion.Usage != nil {
		response.Tokens = completion.Usage.TotalTokens
		response.Metadata["prompt_tokens"] = completion.Usage.PromptTokens
		response.Metadata["completion_tokens"] = completion.Usage.CompletionTokens
		response.Metadata["total_tokens"] = completion.Usage.TotalTokens
	}

	// Add finish reason if available
	if completion.FinishReason != "" {
		response.Metadata["finish_reason"] = completion.FinishReason
	}

	// Merge request metadata
	if req.Metadata != nil {
		for k, v := range req.Metadata {
			response.Metadata[k] = v
		}
	}

	s.logger.Info("Chat completion successful",
		zap.String("model", model),
		zap.Int("tokens", response.Tokens),
	)

	return response, nil
}

// Generate performs text generation
func (s *AIAppService) Generate(ctx context.Context, req *dtos.GenerateRequest) (*dtos.GenerateResponse, error) {
	if req.Prompt == "" {
		return nil, fmt.Errorf("prompt is required")
	}

	// Set default model if not provided
	model := req.Model
	if model == "" {
		model = "gpt-3.5-turbo"
	}

	s.logger.Info("Generate request",
		zap.String("model", model),
		zap.Int("prompt_length", len(req.Prompt)),
	)

	// Build completion options
	options := &llm.CompletionOptions{
		Model:       model,
		Temperature: req.Temperature,
		MaxTokens:   req.MaxTokens,
	}

	if req.Temperature == 0 {
		options.Temperature = 0.7 // default
	}

	if req.MaxTokens == 0 {
		options.MaxTokens = 1000 // default
	}

	// Call LLM client
	completion, err := s.llmClient.Complete(ctx, req.Prompt, options)
	if err != nil {
		s.logger.Error("Text generation failed",
			zap.String("model", model),
			zap.Error(err),
		)
		return nil, fmt.Errorf("text generation failed: %w", err)
	}

	// Build response
	response := &dtos.GenerateResponse{
		Content:  completion.Text,
		Model:    completion.Model,
		Tokens:   0,
		Metadata: make(map[string]interface{}),
	}

	// Add token usage if available
	if completion.Usage != nil {
		response.Tokens = completion.Usage.TotalTokens
		response.Metadata["prompt_tokens"] = completion.Usage.PromptTokens
		response.Metadata["completion_tokens"] = completion.Usage.CompletionTokens
		response.Metadata["total_tokens"] = completion.Usage.TotalTokens
	}

	// Add finish reason if available
	if completion.FinishReason != "" {
		response.Metadata["finish_reason"] = completion.FinishReason
	}

	// Merge request metadata
	if req.Metadata != nil {
		for k, v := range req.Metadata {
			response.Metadata[k] = v
		}
	}

	s.logger.Info("Text generation successful",
		zap.String("model", model),
		zap.Int("tokens", response.Tokens),
	)

	return response, nil
}

// Embed generates embeddings
func (s *AIAppService) Embed(ctx context.Context, req *dtos.EmbedRequest) (*dtos.EmbedResponse, error) {
	if req.Text == "" {
		return nil, fmt.Errorf("text is required")
	}

	// Set default model if not provided
	model := req.Model
	if model == "" {
		model = "text-embedding-ada-002"
	}

	s.logger.Info("Embed request",
		zap.String("model", model),
		zap.Int("text_length", len(req.Text)),
	)

	// Call LLM client
	embeddings, err := s.llmClient.Embed(ctx, []string{req.Text})
	if err != nil {
		s.logger.Error("Embedding generation failed",
			zap.String("model", model),
			zap.Error(err),
		)
		return nil, fmt.Errorf("embedding generation failed: %w", err)
	}

	if len(embeddings) == 0 {
		return nil, fmt.Errorf("no embeddings returned")
	}

	// Build response
	response := &dtos.EmbedResponse{
		Embedding: embeddings[0],
		Model:     model,
		Metadata:  make(map[string]interface{}),
	}

	// Add embedding dimensions
	response.Metadata["dimensions"] = len(embeddings[0])

	// Merge request metadata
	if req.Metadata != nil {
		for k, v := range req.Metadata {
			response.Metadata[k] = v
		}
	}

	s.logger.Info("Embedding generation successful",
		zap.String("model", model),
		zap.Int("dimensions", len(embeddings[0])),
	)

	return response, nil
}

// ListModels lists available AI models
func (s *AIAppService) ListModels(ctx context.Context) ([]string, error) {
	s.logger.Info("Listing AI models")

	// Return common models supported by the LLM clients
	models := []string{
		// OpenAI models
		"gpt-4",
		"gpt-4-turbo",
		"gpt-3.5-turbo",
		"text-embedding-ada-002",
		"text-embedding-3-small",
		"text-embedding-3-large",
		// Gemini models
		"gemini-pro",
		"gemini-pro-vision",
		"embedding-001",
		// GLM models
		"glm-4",
		"glm-4-plus",
		"embedding-2",
	}

	s.logger.Info("Listed AI models", zap.Int("count", len(models)))
	return models, nil
}
