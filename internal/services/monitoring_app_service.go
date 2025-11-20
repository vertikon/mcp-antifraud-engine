package services

import (
	"context"
	"runtime"
	"time"

	"github.com/vertikon/mcp-hulk/internal/monitoring/health"
	"github.com/vertikon/mcp-hulk/internal/monitoring/observability"
	"github.com/vertikon/mcp-hulk/pkg/logger"
	"go.uber.org/zap"
)

// MonitoringAppService provides application-level monitoring services
type MonitoringAppService struct {
	metricsCollector *observability.MetricsCollector
	healthMonitor    *health.HealthMonitor
	logger           *zap.Logger
}

// NewMonitoringAppService creates a new monitoring app service
func NewMonitoringAppService(metricsCollector *observability.MetricsCollector, healthMonitor *health.HealthMonitor) *MonitoringAppService {
	return &MonitoringAppService{
		metricsCollector: metricsCollector,
		healthMonitor:    healthMonitor,
		logger:           logger.Get(),
	}
}

// GetMetrics retrieves system metrics
func (s *MonitoringAppService) GetMetrics(ctx context.Context) (map[string]interface{}, error) {
	s.logger.Info("Getting metrics")

	metrics := make(map[string]interface{})

	// Get Prometheus metrics if available
	if s.metricsCollector != nil {
		allMetrics := s.metricsCollector.GetAllMetrics()
		metricsMap := make(map[string]interface{})
		for name, metric := range allMetrics {
			metricsMap[name] = map[string]interface{}{
				"type":      string(metric.Type),
				"value":     metric.Value,
				"labels":    metric.Labels,
				"timestamp": metric.Timestamp,
			}
		}
		metrics["prometheus"] = metricsMap
	}

	// Add system metrics
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	metrics["system"] = map[string]interface{}{
		"memory": map[string]interface{}{
			"allocated":      m.Alloc,
			"total_allocated": m.TotalAlloc,
			"sys":            m.Sys,
			"num_gc":         m.NumGC,
		},
		"goroutines": runtime.NumGoroutine(),
		"cpu_count":  runtime.NumCPU(),
	}

	// Add timestamp
	metrics["timestamp"] = time.Now()

	s.logger.Info("Retrieved metrics", zap.Int("metric_count", len(metrics)))
	return metrics, nil
}

// GetHealth checks system health
func (s *MonitoringAppService) GetHealth(ctx context.Context) (map[string]interface{}, error) {
	s.logger.Info("Checking health")

	healthStatus := map[string]interface{}{
		"status":    "healthy",
		"timestamp": time.Now(),
	}

	// Get health checks if available
	if s.healthMonitor != nil {
		overallStatus := s.healthMonitor.GetOverallStatus()
		healthStatus["status"] = string(overallStatus)

		// Get component health
		stats := s.healthMonitor.CheckHealth(ctx)
		componentsMap := make(map[string]interface{})
		for name, component := range stats.Components {
			componentsMap[name] = map[string]interface{}{
				"status":       string(component.Status),
				"last_check":   component.LastCheck,
				"checks_count": len(component.Checks),
			}
		}
		healthStatus["components"] = componentsMap
		healthStatus["total_components"] = stats.TotalComponents
		healthStatus["healthy_components"] = stats.HealthyComponents
		healthStatus["degraded_components"] = stats.DegradedComponents
		healthStatus["unhealthy_components"] = stats.UnhealthyComponents
	}

	// Basic system checks
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	// Check memory pressure
	memPressure := float64(m.Alloc) / float64(m.Sys) * 100
	if memPressure > 90 {
		healthStatus["status"] = "degraded"
		healthStatus["warnings"] = []string{"High memory usage detected"}
	}

	// Check goroutine count
	goroutines := runtime.NumGoroutine()
	if goroutines > 1000 {
		healthStatus["status"] = "degraded"
		if warnings, ok := healthStatus["warnings"].([]string); ok {
			healthStatus["warnings"] = append(warnings, "High goroutine count detected")
		} else {
			healthStatus["warnings"] = []string{"High goroutine count detected"}
		}
	}

	s.logger.Info("Health check completed", zap.String("status", healthStatus["status"].(string)))
	return healthStatus, nil
}

// GetStatus gets system status
func (s *MonitoringAppService) GetStatus(ctx context.Context) (map[string]interface{}, error) {
	s.logger.Info("Getting status")

	status := map[string]interface{}{
		"status":    "operational",
		"timestamp": time.Now(),
	}

	// Get metrics summary
	if s.metricsCollector != nil {
		allMetrics := s.metricsCollector.GetAllMetrics()
		status["metrics_count"] = len(allMetrics)
	}

	// System info
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	status["system"] = map[string]interface{}{
		"goroutines": runtime.NumGoroutine(),
		"cpu_count":  runtime.NumCPU(),
		"memory": map[string]interface{}{
			"allocated_mb": m.Alloc / 1024 / 1024,
			"sys_mb":       m.Sys / 1024 / 1024,
		},
	}

	// Health status
	if s.healthMonitor != nil {
		overallStatus := s.healthMonitor.GetOverallStatus()
		status["health_status"] = string(overallStatus)
	} else {
		status["health_status"] = "unknown"
	}

	s.logger.Info("Status retrieved")
	return status, nil
}
