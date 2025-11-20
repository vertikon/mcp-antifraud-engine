package services

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMonitoringAppService_GetMetrics(t *testing.T) {
	tests := []struct {
		name    string
		wantErr bool
	}{
		{
			name:    "successful metrics retrieval",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Use nil for components - service handles nil gracefully
			service := NewMonitoringAppService(nil, nil)
			result, err := service.GetMetrics(context.Background())

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				assert.Contains(t, result, "system")
				assert.Contains(t, result, "timestamp")
			}
		})
	}
}

func TestMonitoringAppService_GetHealth(t *testing.T) {
	tests := []struct {
		name    string
		wantErr bool
	}{
		{
			name:    "health check",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Use nil for components - service handles nil gracefully
			service := NewMonitoringAppService(nil, nil)
			result, err := service.GetHealth(context.Background())

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				assert.Contains(t, result, "status")
				assert.Contains(t, result, "timestamp")
			}
		})
	}
}

func TestMonitoringAppService_GetStatus(t *testing.T) {
	// Use nil for components - service handles nil gracefully
	service := NewMonitoringAppService(nil, nil)
	result, err := service.GetStatus(context.Background())

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Contains(t, result, "status")
	assert.Contains(t, result, "timestamp")
	assert.Contains(t, result, "system")
}

