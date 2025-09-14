package handlers

import (
	"fmt"
	"net/http"
	"time"

	"f1-dashboard-backend/internal/alerting"
	"f1-dashboard-backend/internal/health"
	"f1-dashboard-backend/internal/logging"
	"f1-dashboard-backend/internal/monitoring"

	"github.com/gin-gonic/gin"
)

// MonitoringHandler handles monitoring-related HTTP requests
type MonitoringHandler struct {
	metricsManager *monitoring.MetricsManager
	healthChecker  *health.HealthChecker
	alertManager   *alerting.AlertManager
	logger         *logging.F1Logger
}

// NewMonitoringHandler creates a new monitoring handler
func NewMonitoringHandler(
	metricsManager *monitoring.MetricsManager,
	healthChecker *health.HealthChecker,
	alertManager *alerting.AlertManager,
	logger *logging.F1Logger,
) *MonitoringHandler {
	return &MonitoringHandler{
		metricsManager: metricsManager,
		healthChecker:  healthChecker,
		alertManager:   alertManager,
		logger:         logger,
	}
}

// GetMetrics returns all metrics
func (mh *MonitoringHandler) GetMetrics(c *gin.Context) {
	collector := mh.metricsManager.GetCollector()
	metrics := collector.GetAllMetrics()

	c.JSON(http.StatusOK, gin.H{
		"metrics": metrics,
		"total":   len(metrics),
	})
}

// GetMetricsByType returns metrics filtered by type
func (mh *MonitoringHandler) GetMetricsByType(c *gin.Context) {
	metricType := c.Param("type")

	collector := mh.metricsManager.GetCollector()
	metrics := collector.GetMetricsByType(monitoring.MetricType(metricType))

	c.JSON(http.StatusOK, gin.H{
		"metrics": metrics,
		"type":    metricType,
		"total":   len(metrics),
	})
}

// GetMetricsByName returns metrics filtered by name
func (mh *MonitoringHandler) GetMetricsByName(c *gin.Context) {
	metricName := c.Param("name")

	collector := mh.metricsManager.GetCollector()
	metrics := collector.GetMetricsByName(metricName)

	c.JSON(http.StatusOK, gin.H{
		"metrics": metrics,
		"name":    metricName,
		"total":   len(metrics),
	})
}

// GetMetricsSummary returns a summary of all metrics
func (mh *MonitoringHandler) GetMetricsSummary(c *gin.Context) {
	summary := mh.metricsManager.GetMetricsSummary()

	c.JSON(http.StatusOK, summary)
}

// GetSystemMetrics returns system-level metrics
func (mh *MonitoringHandler) GetSystemMetrics(c *gin.Context) {
	metrics := mh.metricsManager.GetSystemMetrics()

	c.JSON(http.StatusOK, metrics)
}

// GetHealthCheck returns the health status of all components
func (mh *MonitoringHandler) GetHealthCheck(c *gin.Context) {
	results := mh.healthChecker.CheckAll(c.Request.Context())
	overallStatus := mh.healthChecker.GetOverallStatus(results)

	response := health.NewHealthResponse(mh.healthChecker, results, "1.0.0")

	// Set status code based on overall health
	switch overallStatus {
	case health.StatusHealthy:
		c.JSON(http.StatusOK, response)
	case health.StatusDegraded:
		c.JSON(http.StatusOK, response) // Still OK but degraded
	case health.StatusUnhealthy:
		c.JSON(http.StatusServiceUnavailable, response)
	default:
		c.JSON(http.StatusInternalServerError, response)
	}
}

// GetReadinessCheck returns the readiness status
func (mh *MonitoringHandler) GetReadinessCheck(c *gin.Context) {
	results := mh.healthChecker.CheckAll(c.Request.Context())

	// Check critical components
	criticalComponents := []string{"database", "redis"}
	allReady := true

	for _, component := range criticalComponents {
		if result, exists := results[component]; exists {
			if result.Status != health.StatusHealthy {
				allReady = false
				break
			}
		} else {
			allReady = false
			break
		}
	}

	if allReady {
		c.JSON(http.StatusOK, gin.H{
			"status": "ready",
			"time":   time.Now(),
		})
	} else {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"status": "not_ready",
			"time":   time.Now(),
		})
	}
}

// GetLivenessCheck returns the liveness status
func (mh *MonitoringHandler) GetLivenessCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "alive",
		"time":   time.Now(),
	})
}

// GetAlerts returns all alerts
func (mh *MonitoringHandler) GetAlerts(c *gin.Context) {
	alerts := mh.alertManager.GetAlerts()

	c.JSON(http.StatusOK, gin.H{
		"alerts": alerts,
		"total":  len(alerts),
	})
}

// GetActiveAlerts returns all active alerts
func (mh *MonitoringHandler) GetActiveAlerts(c *gin.Context) {
	alerts := mh.alertManager.GetActiveAlerts()

	c.JSON(http.StatusOK, gin.H{
		"alerts": alerts,
		"total":  len(alerts),
	})
}

// GetAlertsByLevel returns alerts filtered by level
func (mh *MonitoringHandler) GetAlertsByLevel(c *gin.Context) {
	level := c.Param("level")

	alerts := mh.alertManager.GetAlertsByLevel(alerting.AlertLevel(level))

	c.JSON(http.StatusOK, gin.H{
		"alerts": alerts,
		"level":  level,
		"total":  len(alerts),
	})
}

// GetAlertsByComponent returns alerts filtered by component
func (mh *MonitoringHandler) GetAlertsByComponent(c *gin.Context) {
	component := c.Param("component")

	alerts := mh.alertManager.GetAlertsByComponent(component)

	c.JSON(http.StatusOK, gin.H{
		"alerts":    alerts,
		"component": component,
		"total":     len(alerts),
	})
}

// GetAlertSummary returns a summary of all alerts
func (mh *MonitoringHandler) GetAlertSummary(c *gin.Context) {
	summary := mh.alertManager.GetAlertSummary()

	c.JSON(http.StatusOK, summary)
}

// ResolveAlert resolves an alert
func (mh *MonitoringHandler) ResolveAlert(c *gin.Context) {
	alertID := c.Param("id")

	if err := mh.alertManager.ResolveAlert(alertID); err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Alert not found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "Alert resolved successfully",
		"alert_id": alertID,
	})
}

// GetDashboard returns a comprehensive monitoring dashboard
func (mh *MonitoringHandler) GetDashboard(c *gin.Context) {
	// Get all monitoring data
	metricsSummary := mh.metricsManager.GetMetricsSummary()
	healthResults := mh.healthChecker.CheckAll(c.Request.Context())
	alertSummary := mh.alertManager.GetAlertSummary()

	// Create dashboard response
	dashboard := gin.H{
		"timestamp": time.Now(),
		"metrics":   metricsSummary,
		"health": gin.H{
			"overall_status": mh.healthChecker.GetOverallStatus(healthResults),
			"components":     healthResults,
		},
		"alerts": alertSummary,
		"system": gin.H{
			"uptime": mh.healthChecker.GetUptime().String(),
		},
	}

	c.JSON(http.StatusOK, dashboard)
}

// GetLogs returns recent logs (simplified implementation)
func (mh *MonitoringHandler) GetLogs(c *gin.Context) {
	// This is a simplified implementation
	// In a real implementation, you'd query a log storage system

	logs := []gin.H{
		{
			"timestamp": time.Now().Add(-5 * time.Minute),
			"level":     "info",
			"message":   "System started successfully",
			"component": "system",
		},
		{
			"timestamp": time.Now().Add(-3 * time.Minute),
			"level":     "info",
			"message":   "Database connection established",
			"component": "database",
		},
		{
			"timestamp": time.Now().Add(-1 * time.Minute),
			"level":     "warn",
			"message":   "High memory usage detected",
			"component": "system",
		},
	}

	c.JSON(http.StatusOK, gin.H{
		"logs":  logs,
		"total": len(logs),
	})
}

// GetPerformanceMetrics returns performance-related metrics
func (mh *MonitoringHandler) GetPerformanceMetrics(c *gin.Context) {
	collector := mh.metricsManager.GetCollector()

	// Get performance-related metrics
	httpMetrics := collector.GetMetricsByName(monitoring.MetricHTTPRequestDuration)
	databaseMetrics := collector.GetMetricsByName(monitoring.MetricDatabaseQueryDuration)
	redisMetrics := collector.GetMetricsByName(monitoring.MetricRedisOperationDuration)
	schedulerMetrics := collector.GetMetricsByName(monitoring.MetricSchedulerJobDuration)

	performance := gin.H{
		"http": gin.H{
			"request_duration": httpMetrics,
		},
		"database": gin.H{
			"query_duration": databaseMetrics,
		},
		"redis": gin.H{
			"operation_duration": redisMetrics,
		},
		"scheduler": gin.H{
			"job_duration": schedulerMetrics,
		},
	}

	c.JSON(http.StatusOK, performance)
}

// GetErrorMetrics returns error-related metrics
func (mh *MonitoringHandler) GetErrorMetrics(c *gin.Context) {
	collector := mh.metricsManager.GetCollector()

	// Get error metrics
	databaseErrors := collector.GetMetricsByName(monitoring.MetricDatabaseErrorsTotal)
	redisErrors := collector.GetMetricsByName(monitoring.MetricRedisErrorsTotal)
	pythonErrors := collector.GetMetricsByName(monitoring.MetricPythonServiceErrorsTotal)
	schedulerErrors := collector.GetMetricsByName(monitoring.MetricSchedulerJobsFailed)

	errors := gin.H{
		"database": gin.H{
			"errors": databaseErrors,
		},
		"redis": gin.H{
			"errors": redisErrors,
		},
		"python_service": gin.H{
			"errors": pythonErrors,
		},
		"scheduler": gin.H{
			"failed_jobs": schedulerErrors,
		},
	}

	c.JSON(http.StatusOK, errors)
}

// GetResourceMetrics returns resource usage metrics
func (mh *MonitoringHandler) GetResourceMetrics(c *gin.Context) {
	collector := mh.metricsManager.GetCollector()

	// Get resource metrics
	memoryMetrics := collector.GetMetricsByName(monitoring.MetricSystemMemoryUsage)
	cpuMetrics := collector.GetMetricsByName(monitoring.MetricSystemCPUUsage)
	goroutineMetrics := collector.GetMetricsByName(monitoring.MetricSystemGoroutines)

	resources := gin.H{
		"memory": gin.H{
			"usage": memoryMetrics,
		},
		"cpu": gin.H{
			"usage": cpuMetrics,
		},
		"goroutines": goroutineMetrics,
	}

	c.JSON(http.StatusOK, resources)
}

// ExportMetrics exports metrics in Prometheus format
func (mh *MonitoringHandler) ExportMetrics(c *gin.Context) {
	collector := mh.metricsManager.GetCollector()
	metrics := collector.GetAllMetrics()

	// Convert to Prometheus format
	prometheusFormat := "# HELP f1_dashboard_metrics F1 Dashboard Metrics\n# TYPE f1_dashboard_metrics counter\n"

	for _, metric := range metrics {
		labels := ""
		for k, v := range metric.Labels {
			labels += fmt.Sprintf(",%s=\"%s\"", k, v)
		}

		prometheusFormat += fmt.Sprintf("f1_dashboard_%s%s %f\n",
			metric.Name, labels, metric.Value)
	}

	c.Header("Content-Type", "text/plain")
	c.String(http.StatusOK, prometheusFormat)
}

// GetMonitoringConfig returns the current monitoring configuration
func (mh *MonitoringHandler) GetMonitoringConfig(c *gin.Context) {
	config := gin.H{
		"metrics": gin.H{
			"enabled": true,
			"types":   []string{"counter", "gauge", "histogram", "summary"},
		},
		"health": gin.H{
			"enabled": true,
			"timeout": "5s",
		},
		"alerts": gin.H{
			"enabled": true,
			"levels":  []string{"info", "warning", "error", "critical"},
		},
		"logging": gin.H{
			"enabled": true,
			"level":   "info",
		},
	}

	c.JSON(http.StatusOK, config)
}
