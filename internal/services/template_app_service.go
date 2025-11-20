package services

import (
	"context"
	"fmt"
	"time"

	"github.com/vertikon/mcp-hulk/internal/application/dtos"
	"github.com/vertikon/mcp-hulk/internal/domain/entities"
	"github.com/vertikon/mcp-hulk/internal/domain/repositories"
	"github.com/vertikon/mcp-hulk/internal/domain/value_objects"
	"github.com/vertikon/mcp-hulk/pkg/logger"
	"go.uber.org/zap"
)

// TemplateAppService provides application-level template services
type TemplateAppService struct {
	templateRepo repositories.TemplateRepository
	logger       *zap.Logger
}

// NewTemplateAppService creates a new template app service
func NewTemplateAppService(templateRepo repositories.TemplateRepository) *TemplateAppService {
	return &TemplateAppService{
		templateRepo: templateRepo,
		logger:       logger.Get(),
	}
}

// CreateTemplate creates a new template
func (s *TemplateAppService) CreateTemplate(ctx context.Context, req *dtos.CreateTemplateRequest) (*dtos.TemplateResponse, error) {
	// Validate request
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("invalid request: %w", err)
	}

	s.logger.Info("Creating template", zap.String("name", req.Name))

	// Extract stack from metadata or use default
	stackStr := "go-premium" // default
	if req.Metadata != nil {
		if s, ok := req.Metadata["stack"].(string); ok && s != "" {
			stackStr = s
		}
	}

	stack, err := value_objects.NewStackType(stackStr)
	if err != nil {
		return nil, fmt.Errorf("invalid stack type: %w", err)
	}

	// Create template entity
	template, err := entities.NewTemplate(req.Name, req.Description, stack, req.Content)
	if err != nil {
		return nil, fmt.Errorf("failed to create template entity: %w", err)
	}

	// Extract variables from metadata if provided
	if req.Metadata != nil {
		if vars, ok := req.Metadata["variables"].([]interface{}); ok {
			for _, v := range vars {
				if varName, ok := v.(string); ok {
					if err := template.AddVariable(varName); err != nil {
						s.logger.Warn("Failed to add variable",
							zap.String("template_id", template.ID()),
							zap.String("variable", varName),
							zap.Error(err),
						)
					}
				}
			}
		}
	}

	// Save to repository
	if err := s.templateRepo.Save(ctx, template); err != nil {
		s.logger.Error("Failed to save template",
			zap.String("id", template.ID()),
			zap.Error(err),
		)
		return nil, fmt.Errorf("failed to save template: %w", err)
	}

	s.logger.Info("Template created successfully", zap.String("id", template.ID()))

	return s.entityToDTO(template, req.Metadata), nil
}

// ListTemplates lists all templates
func (s *TemplateAppService) ListTemplates(ctx context.Context) ([]*dtos.TemplateResponse, error) {
	s.logger.Info("Listing templates")

	// Build filters
	filters := &repositories.TemplateFilters{
		Limit:  100, // default limit
		Offset: 0,
	}

	// Query repository
	templates, err := s.templateRepo.List(ctx, filters)
	if err != nil {
		s.logger.Error("Failed to list templates", zap.Error(err))
		return nil, fmt.Errorf("failed to list templates: %w", err)
	}

	// Convert to DTOs
	responses := make([]*dtos.TemplateResponse, len(templates))
	for i, template := range templates {
		responses[i] = s.entityToDTO(template, nil)
	}

	s.logger.Info("Listed templates", zap.Int("count", len(responses)))
	return responses, nil
}

// GetTemplate retrieves a template by ID
func (s *TemplateAppService) GetTemplate(ctx context.Context, id string) (*dtos.TemplateResponse, error) {
	if id == "" {
		return nil, fmt.Errorf("template ID is required")
	}

	s.logger.Info("Getting template", zap.String("id", id))

	// Query repository
	template, err := s.templateRepo.FindByID(ctx, id)
	if err != nil {
		s.logger.Warn("Template not found", zap.String("id", id), zap.Error(err))
		return nil, fmt.Errorf("template not found: %w", err)
	}

	return s.entityToDTO(template, nil), nil
}

// UpdateTemplate updates a template
func (s *TemplateAppService) UpdateTemplate(ctx context.Context, id string, req *dtos.UpdateTemplateRequest) (*dtos.TemplateResponse, error) {
	if id == "" {
		return nil, fmt.Errorf("template ID is required")
	}

	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("invalid request: %w", err)
	}

	s.logger.Info("Updating template", zap.String("id", id))

	// Get existing template
	template, err := s.templateRepo.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("template not found: %w", err)
	}

	// Update content if provided
	if req.Content != "" {
		if err := template.SetContent(req.Content); err != nil {
			return nil, fmt.Errorf("failed to update content: %w", err)
		}
		template.IncrementVersion()
	}

	// Save updated template
	if err := s.templateRepo.Save(ctx, template); err != nil {
		s.logger.Error("Failed to update template", zap.String("id", id), zap.Error(err))
		return nil, fmt.Errorf("failed to update template: %w", err)
	}

	s.logger.Info("Template updated successfully", zap.String("id", id))
	return s.entityToDTO(template, req.Metadata), nil
}

// DeleteTemplate deletes a template
func (s *TemplateAppService) DeleteTemplate(ctx context.Context, id string) error {
	if id == "" {
		return fmt.Errorf("template ID is required")
	}

	s.logger.Info("Deleting template", zap.String("id", id))

	// Check if template exists
	exists, err := s.templateRepo.Exists(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to check template existence: %w", err)
	}

	if !exists {
		return fmt.Errorf("template not found: %s", id)
	}

	// Delete from repository
	if err := s.templateRepo.Delete(ctx, id); err != nil {
		s.logger.Error("Failed to delete template", zap.String("id", id), zap.Error(err))
		return fmt.Errorf("failed to delete template: %w", err)
	}

	s.logger.Info("Template deleted successfully", zap.String("id", id))
	return nil
}

// entityToDTO converts a Template entity to DTO
func (s *TemplateAppService) entityToDTO(template *entities.Template, metadata map[string]interface{}) *dtos.TemplateResponse {
	// Build metadata map
	meta := make(map[string]interface{})
	if metadata != nil {
		for k, v := range metadata {
			meta[k] = v
		}
	}

	// Add template-specific metadata
	meta["stack"] = string(template.Stack())
	meta["version"] = template.Version()
	meta["variables"] = template.Variables()

	return &dtos.TemplateResponse{
		ID:          template.ID(),
		Name:        template.Name(),
		Description: template.Description(),
		Content:     template.Content(),
		Metadata:    meta,
		CreatedAt:   template.CreatedAt().Format(time.RFC3339),
		UpdatedAt:   template.UpdatedAt().Format(time.RFC3339),
	}
}
