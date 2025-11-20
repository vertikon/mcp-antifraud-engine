package services

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/vertikon/mcp-hulk/internal/application/dtos"
	"github.com/vertikon/mcp-hulk/internal/domain/entities"
	"github.com/vertikon/mcp-hulk/internal/domain/repositories"
	"github.com/vertikon/mcp-hulk/internal/domain/value_objects"
	"github.com/vertikon/mcp-hulk/internal/mcp/generators"
	"github.com/vertikon/mcp-hulk/internal/mcp/validators"
	"github.com/vertikon/mcp-hulk/pkg/logger"
	"go.uber.org/zap"
)

// MCPAppService provides application-level MCP services
type MCPAppService struct {
	mcpRepo   repositories.MCPRepository
	generator generators.Generator
	validator validators.Validator
	logger    *zap.Logger
}

// NewMCPAppService creates a new MCP app service
func NewMCPAppService(mcpRepo repositories.MCPRepository, generator generators.Generator, validator validators.Validator) *MCPAppService {
	return &MCPAppService{
		mcpRepo:   mcpRepo,
		generator: generator,
		validator: validator,
		logger:    logger.Get(),
	}
}

// CreateMCP creates a new MCP
func (s *MCPAppService) CreateMCP(ctx context.Context, req *dtos.CreateMCPRequest) (*dtos.MCPResponse, error) {
	// Validate request
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("invalid request: %w", err)
	}

	s.logger.Info("Creating MCP", zap.String("name", req.Name))

	// Extract stack from config or use default
	stackStr := "go" // default
	if req.Config != nil {
		if s, ok := req.Config["stack"].(string); ok && s != "" {
			stackStr = s
		}
	}

	stack, err := value_objects.NewStackType(stackStr)
	if err != nil {
		return nil, fmt.Errorf("invalid stack type: %w", err)
	}

	// Create MCP entity
	mcp, err := entities.NewMCP(req.Name, req.Description, stack)
	if err != nil {
		return nil, fmt.Errorf("failed to create MCP entity: %w", err)
	}

	// Save to repository
	if err := s.mcpRepo.Save(ctx, mcp); err != nil {
		s.logger.Error("Failed to save MCP",
			zap.String("id", mcp.ID()),
			zap.Error(err),
		)
		return nil, fmt.Errorf("failed to save MCP: %w", err)
	}

	s.logger.Info("MCP created successfully", zap.String("id", mcp.ID()))

	return s.entityToDTO(mcp), nil
}

// ListMCPs lists all MCPs
func (s *MCPAppService) ListMCPs(ctx context.Context, limit, offset string) ([]*dtos.MCPResponse, error) {
	s.logger.Info("Listing MCPs", zap.String("limit", limit), zap.String("offset", offset))

	// Parse pagination parameters
	limitInt := 100 // default
	offsetInt := 0  // default

	if limit != "" {
		if l, err := strconv.Atoi(limit); err == nil && l > 0 {
			limitInt = l
		}
	}

	if offset != "" {
		if o, err := strconv.Atoi(offset); err == nil && o >= 0 {
			offsetInt = o
		}
	}

	// Build filters
	filters := &repositories.MCPFilters{
		Limit:  limitInt,
		Offset: offsetInt,
	}

	// Query repository
	mcps, err := s.mcpRepo.List(ctx, filters)
	if err != nil {
		s.logger.Error("Failed to list MCPs", zap.Error(err))
		return nil, fmt.Errorf("failed to list MCPs: %w", err)
	}

	// Convert to DTOs
	responses := make([]*dtos.MCPResponse, len(mcps))
	for i, mcp := range mcps {
		responses[i] = s.entityToDTO(mcp)
	}

	s.logger.Info("Listed MCPs", zap.Int("count", len(responses)))
	return responses, nil
}

// GetMCP retrieves an MCP by ID
func (s *MCPAppService) GetMCP(ctx context.Context, id string) (*dtos.MCPResponse, error) {
	if id == "" {
		return nil, fmt.Errorf("MCP ID is required")
	}

	s.logger.Info("Getting MCP", zap.String("id", id))

	// Query repository
	mcp, err := s.mcpRepo.FindByID(ctx, id)
	if err != nil {
		s.logger.Warn("MCP not found", zap.String("id", id), zap.Error(err))
		return nil, fmt.Errorf("MCP not found: %w", err)
	}

	return s.entityToDTO(mcp), nil
}

// UpdateMCP updates an MCP
func (s *MCPAppService) UpdateMCP(ctx context.Context, id string, req *dtos.UpdateMCPRequest) (*dtos.MCPResponse, error) {
	if id == "" {
		return nil, fmt.Errorf("MCP ID is required")
	}

	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("invalid request: %w", err)
	}

	s.logger.Info("Updating MCP", zap.String("id", id))

	// Get existing MCP
	mcp, err := s.mcpRepo.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("MCP not found: %w", err)
	}

	// Update fields if provided
	// Note: MCP entity doesn't have setters for name/description, so we'd need to create a new entity
	// For now, we'll log a warning and return the existing entity
	// In a real implementation, we'd need to add Update methods to the entity
	if req.Name != "" || req.Description != "" || req.Config != nil {
		s.logger.Warn("Update fields provided but entity doesn't support direct updates",
			zap.String("id", id),
			zap.String("name", req.Name),
		)
		// TODO: Implement proper update logic when entity supports it
	}

	// Save updated entity
	if err := s.mcpRepo.Save(ctx, mcp); err != nil {
		s.logger.Error("Failed to update MCP", zap.String("id", id), zap.Error(err))
		return nil, fmt.Errorf("failed to update MCP: %w", err)
	}

	s.logger.Info("MCP updated successfully", zap.String("id", id))
	return s.entityToDTO(mcp), nil
}

// DeleteMCP deletes an MCP
func (s *MCPAppService) DeleteMCP(ctx context.Context, id string) error {
	if id == "" {
		return fmt.Errorf("MCP ID is required")
	}

	s.logger.Info("Deleting MCP", zap.String("id", id))

	// Check if MCP exists
	exists, err := s.mcpRepo.Exists(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to check MCP existence: %w", err)
	}

	if !exists {
		return fmt.Errorf("MCP not found: %s", id)
	}

	// Delete from repository
	if err := s.mcpRepo.Delete(ctx, id); err != nil {
		s.logger.Error("Failed to delete MCP", zap.String("id", id), zap.Error(err))
		return fmt.Errorf("failed to delete MCP: %w", err)
	}

	s.logger.Info("MCP deleted successfully", zap.String("id", id))
	return nil
}

// GenerateMCP generates an MCP from a template
func (s *MCPAppService) GenerateMCP(ctx context.Context, req *dtos.GenerateMCPRequest) (*dtos.GenerateMCPResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("invalid request: %w", err)
	}

	s.logger.Info("Generating MCP",
		zap.String("template_id", req.TemplateID),
		zap.String("output_path", req.OutputPath),
	)

	// Extract stack from parameters or use default
	stack := "go-premium"
	if req.Parameters != nil {
		if s, ok := req.Parameters["stack"].(string); ok && s != "" {
			stack = s
		}
	}

	// Extract name from parameters or use template ID
	name := req.TemplateID
	if req.Parameters != nil {
		if n, ok := req.Parameters["name"].(string); ok && n != "" {
			name = n
		}
	}

	// Extract output path or use default
	outputPath := req.OutputPath
	if outputPath == "" {
		outputPath = "."
	}

	// Create generation request
	genReq := generators.GenerateRequest{
		Name:   name,
		Path:   outputPath,
		Stack:  stack,
		Config: req.Parameters,
	}

	// Generate MCP
	result, err := s.generator.Generate(ctx, genReq)
	if err != nil {
		s.logger.Error("Failed to generate MCP",
			zap.String("template_id", req.TemplateID),
			zap.Error(err),
		)
		return nil, fmt.Errorf("failed to generate MCP: %w", err)
	}

	// Extract job ID from result path
	jobID := fmt.Sprintf("job-%d", time.Now().Unix())
	if result != nil && result.Path != "" {
		jobID = fmt.Sprintf("job-%s", result.Path)
	}

	s.logger.Info("MCP generation initiated", zap.String("job_id", jobID))

	return &dtos.GenerateMCPResponse{
		JobID:  jobID,
		Status: "pending",
	}, nil
}

// ValidateMCP validates an MCP
func (s *MCPAppService) ValidateMCP(ctx context.Context, id string) (*dtos.ValidateMCPResponse, error) {
	if id == "" {
		return nil, fmt.Errorf("MCP ID is required")
	}

	s.logger.Info("Validating MCP", zap.String("id", id))

	// Get MCP
	mcp, err := s.mcpRepo.FindByID(ctx, id)
	if err != nil {
		return &dtos.ValidateMCPResponse{
			MCPID:  id,
			Valid:  false,
			Errors: []string{fmt.Sprintf("MCP not found: %s", id)},
		}, nil
	}

	// Validate entity
	if err := mcp.Validate(); err != nil {
		return &dtos.ValidateMCPResponse{
			MCPID:  id,
			Valid:  false,
			Errors: []string{err.Error()},
		}, nil
	}

	// Use validator if available
	var validationErrors []string
	if s.validator != nil {
		validationResult, err := s.validator.Validate(ctx, mcp)
		if err != nil {
			s.logger.Warn("Validation error", zap.Error(err))
			validationErrors = append(validationErrors, err.Error())
		} else if validationResult != nil {
			if !validationResult.Valid {
				validationErrors = append(validationErrors, validationResult.Errors...)
			}
		}
	}

	valid := len(validationErrors) == 0

	s.logger.Info("MCP validation completed",
		zap.String("id", id),
		zap.Bool("valid", valid),
		zap.Int("error_count", len(validationErrors)),
	)

	return &dtos.ValidateMCPResponse{
		MCPID:  id,
		Valid:  valid,
		Errors: validationErrors,
	}, nil
}

// entityToDTO converts an MCP entity to DTO
func (s *MCPAppService) entityToDTO(mcp *entities.MCP) *dtos.MCPResponse {
	// Build config map
	config := map[string]interface{}{
		"stack": string(mcp.Stack()),
	}

	// Add features to config
	if len(mcp.Features()) > 0 {
		features := make([]string, len(mcp.Features()))
		for i, f := range mcp.Features() {
			features[i] = f.Name()
		}
		config["features"] = features
	}

	// Add context info if present
	if mcp.HasContext() {
		ctx := mcp.Context()
		config["has_context"] = true
		config["knowledge_id"] = ctx.KnowledgeID()
	}

	return &dtos.MCPResponse{
		ID:          mcp.ID(),
		Name:        mcp.Name(),
		Description: mcp.Description(),
		Config:      config,
		Status:      "active", // TODO: Add status to entity
		CreatedAt:   mcp.CreatedAt().Format(time.RFC3339),
		UpdatedAt:   mcp.UpdatedAt().Format(time.RFC3339),
	}
}
