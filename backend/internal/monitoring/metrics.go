package monitoring

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"time"
)

// MetricType represents the type of metric
type MetricType string

const (
	MetricTypeCounter   MetricType = "counter"
	MetricTypeGauge     MetricType = "gauge"
	MetricTypeHistogram MetricType = "histogram"
	MetricTypeSummary   MetricType = "summary"
)

// Metric represents a single metric
type Metric struct {
	Name        string                 `json:"name"`
	Type        MetricType             `json:"type"`
	Value       float64                `json:"value"`
	Labels      map[string]string      `json:"labels"`
	Timestamp   time.Time              `json:"timestamp"`
	Description string                 `json:"description,omitempty"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
}

// MetricsCollector collects and stores metrics
type MetricsCollector struct {
	metrics map[string]*Metric
	mutex   sync.RWMutex
	ctx     context.Context
	cancel  context.CancelFunc
}

// NewMetricsCollector creates a new metrics collector
func NewMetricsCollector() *MetricsCollector {
	ctx, cancel := context.WithCancel(context.Background())

	collector := &MetricsCollector{
		metrics: make(map[string]*Metric),
		ctx:     ctx,
		cancel:  cancel,
	}

	// Start background cleanup
	go collector.cleanup()

	return collector
}

// Stop stops the metrics collector
func (mc *MetricsCollector) Stop() {
	mc.cancel()
}

// IncrementCounter increments a counter metric
func (mc *MetricsCollector) IncrementCounter(name string, labels map[string]string) {
	mc.mutex.Lock()
	defer mc.mutex.Unlock()

	key := mc.getMetricKey(name, labels)
	if metric, exists := mc.metrics[key]; exists {
		metric.Value++
		metric.Timestamp = time.Now()
	} else {
		mc.metrics[key] = &Metric{
			Name:      name,
			Type:      MetricTypeCounter,
			Value:     1,
			Labels:    labels,
			Timestamp: time.Now(),
		}
	}
}

// SetGauge sets a gauge metric value
func (mc *MetricsCollector) SetGauge(name string, value float64, labels map[string]string) {
	mc.mutex.Lock()
	defer mc.mutex.Unlock()

	key := mc.getMetricKey(name, labels)
	mc.metrics[key] = &Metric{
		Name:      name,
		Type:      MetricTypeGauge,
		Value:     value,
		Labels:    labels,
		Timestamp: time.Now(),
	}
}

// ObserveHistogram records a value in a histogram
func (mc *MetricsCollector) ObserveHistogram(name string, value float64, labels map[string]string) {
	mc.mutex.Lock()
	defer mc.mutex.Unlock()

	key := mc.getMetricKey(name, labels)
	if metric, exists := mc.metrics[key]; exists {
		// For simplicity, we'll store the latest value
		// In a real implementation, you'd want to store buckets
		metric.Value = value
		metric.Timestamp = time.Now()
	} else {
		mc.metrics[key] = &Metric{
			Name:      name,
			Type:      MetricTypeHistogram,
			Value:     value,
			Labels:    labels,
			Timestamp: time.Now(),
		}
	}
}

// GetMetric retrieves a metric by name and labels
func (mc *MetricsCollector) GetMetric(name string, labels map[string]string) (*Metric, bool) {
	mc.mutex.RLock()
	defer mc.mutex.RUnlock()

	key := mc.getMetricKey(name, labels)
	metric, exists := mc.metrics[key]
	return metric, exists
}

// GetAllMetrics returns all metrics
func (mc *MetricsCollector) GetAllMetrics() map[string]*Metric {
	mc.mutex.RLock()
	defer mc.mutex.RUnlock()

	metrics := make(map[string]*Metric)
	for key, metric := range mc.metrics {
		metrics[key] = metric
	}

	return metrics
}

// GetMetricsByType returns metrics filtered by type
func (mc *MetricsCollector) GetMetricsByType(metricType MetricType) map[string]*Metric {
	mc.mutex.RLock()
	defer mc.mutex.RUnlock()

	metrics := make(map[string]*Metric)
	for key, metric := range mc.metrics {
		if metric.Type == metricType {
			metrics[key] = metric
		}
	}

	return metrics
}

// GetMetricsByName returns metrics filtered by name
func (mc *MetricsCollector) GetMetricsByName(name string) map[string]*Metric {
	mc.mutex.RLock()
	defer mc.mutex.RUnlock()

	metrics := make(map[string]*Metric)
	for key, metric := range mc.metrics {
		if metric.Name == name {
			metrics[key] = metric
		}
	}

	return metrics
}

// getMetricKey generates a unique key for a metric
func (mc *MetricsCollector) getMetricKey(name string, labels map[string]string) string {
	key := name
	for k, v := range labels {
		key += ":" + k + "=" + v
	}
	return key
}

// cleanup removes old metrics periodically
func (mc *MetricsCollector) cleanup() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-mc.ctx.Done():
			return
		case <-ticker.C:
			mc.cleanupOldMetrics()
		}
	}
}

// cleanupOldMetrics removes metrics older than 1 hour
func (mc *MetricsCollector) cleanupOldMetrics() {
	mc.mutex.Lock()
	defer mc.mutex.Unlock()

	cutoff := time.Now().Add(-1 * time.Hour)

	for key, metric := range mc.metrics {
		if metric.Timestamp.Before(cutoff) {
			delete(mc.metrics, key)
		}
	}
}

// Predefined metric names
const (
	// HTTP metrics
	MetricHTTPRequestsTotal     = "http_requests_total"
	MetricHTTPRequestDuration   = "http_request_duration_seconds"
	MetricHTTPResponseSize      = "http_response_size_bytes"
	MetricHTTPActiveConnections = "http_active_connections"

	// Database metrics
	MetricDatabaseConnectionsActive = "database_connections_active"
	MetricDatabaseQueriesTotal      = "database_queries_total"
	MetricDatabaseQueryDuration     = "database_query_duration_seconds"
	MetricDatabaseErrorsTotal       = "database_errors_total"

	// Redis metrics
	MetricRedisConnectionsActive = "redis_connections_active"
	MetricRedisOperationsTotal   = "redis_operations_total"
	MetricRedisOperationDuration = "redis_operation_duration_seconds"
	MetricRedisErrorsTotal       = "redis_errors_total"

	// Scheduler metrics
	MetricSchedulerJobsTotal     = "scheduler_jobs_total"
	MetricSchedulerJobDuration   = "scheduler_job_duration_seconds"
	MetricSchedulerJobsRunning   = "scheduler_jobs_running"
	MetricSchedulerJobsFailed    = "scheduler_jobs_failed"
	MetricSchedulerJobsCompleted = "scheduler_jobs_completed"

	// Queue metrics
	MetricQueueItemsTotal         = "queue_items_total"
	MetricQueueItemsPending       = "queue_items_pending"
	MetricQueueItemsProcessing    = "queue_items_processing"
	MetricQueueItemsCompleted     = "queue_items_completed"
	MetricQueueItemsFailed        = "queue_items_failed"
	MetricQueueProcessingDuration = "queue_processing_duration_seconds"

	// Python service metrics
	MetricPythonServiceRequestsTotal   = "python_service_requests_total"
	MetricPythonServiceRequestDuration = "python_service_request_duration_seconds"
	MetricPythonServiceErrorsTotal     = "python_service_errors_total"

	// System metrics
	MetricSystemMemoryUsage = "system_memory_usage_bytes"
	MetricSystemCPUUsage    = "system_cpu_usage_percent"
	MetricSystemGoroutines  = "system_goroutines"
	MetricSystemUptime      = "system_uptime_seconds"
)

// MetricsManager manages all metrics collection
type MetricsManager struct {
	collector *MetricsCollector
	startTime time.Time
}

// NewMetricsManager creates a new metrics manager
func NewMetricsManager() *MetricsManager {
	return &MetricsManager{
		collector: NewMetricsCollector(),
		startTime: time.Now(),
	}
}

// GetCollector returns the metrics collector
func (mm *MetricsManager) GetCollector() *MetricsCollector {
	return mm.collector
}

// RecordHTTPRequest records an HTTP request metric
func (mm *MetricsManager) RecordHTTPRequest(method, path, status string, duration time.Duration) {
	labels := map[string]string{
		"method": method,
		"path":   path,
		"status": status,
	}

	mm.collector.IncrementCounter(MetricHTTPRequestsTotal, labels)
	mm.collector.ObserveHistogram(MetricHTTPRequestDuration, duration.Seconds(), labels)
}

// RecordDatabaseQuery records a database query metric
func (mm *MetricsManager) RecordDatabaseQuery(operation string, duration time.Duration, success bool) {
	labels := map[string]string{
		"operation": operation,
		"success":   fmt.Sprintf("%t", success),
	}

	mm.collector.IncrementCounter(MetricDatabaseQueriesTotal, labels)
	mm.collector.ObserveHistogram(MetricDatabaseQueryDuration, duration.Seconds(), labels)

	if !success {
		mm.collector.IncrementCounter(MetricDatabaseErrorsTotal, labels)
	}
}

// RecordRedisOperation records a Redis operation metric
func (mm *MetricsManager) RecordRedisOperation(operation string, duration time.Duration, success bool) {
	labels := map[string]string{
		"operation": operation,
		"success":   fmt.Sprintf("%t", success),
	}

	mm.collector.IncrementCounter(MetricRedisOperationsTotal, labels)
	mm.collector.ObserveHistogram(MetricRedisOperationDuration, duration.Seconds(), labels)

	if !success {
		mm.collector.IncrementCounter(MetricRedisErrorsTotal, labels)
	}
}

// RecordSchedulerJob records a scheduler job metric
func (mm *MetricsManager) RecordSchedulerJob(jobType, status string, duration time.Duration) {
	labels := map[string]string{
		"job_type": jobType,
		"status":   status,
	}

	mm.collector.IncrementCounter(MetricSchedulerJobsTotal, labels)
	mm.collector.ObserveHistogram(MetricSchedulerJobDuration, duration.Seconds(), labels)

	switch status {
	case "running":
		mm.collector.IncrementCounter(MetricSchedulerJobsRunning, labels)
	case "completed":
		mm.collector.IncrementCounter(MetricSchedulerJobsCompleted, labels)
	case "failed":
		mm.collector.IncrementCounter(MetricSchedulerJobsFailed, labels)
	}
}

// RecordQueueItem records a queue item metric
func (mm *MetricsManager) RecordQueueItem(itemType, status string, duration time.Duration) {
	labels := map[string]string{
		"item_type": itemType,
		"status":    status,
	}

	mm.collector.IncrementCounter(MetricQueueItemsTotal, labels)
	mm.collector.ObserveHistogram(MetricQueueProcessingDuration, duration.Seconds(), labels)

	switch status {
	case "pending":
		mm.collector.IncrementCounter(MetricQueueItemsPending, labels)
	case "processing":
		mm.collector.IncrementCounter(MetricQueueItemsProcessing, labels)
	case "completed":
		mm.collector.IncrementCounter(MetricQueueItemsCompleted, labels)
	case "failed":
		mm.collector.IncrementCounter(MetricQueueItemsFailed, labels)
	}
}

// RecordPythonServiceRequest records a Python service request metric
func (mm *MetricsManager) RecordPythonServiceRequest(endpoint, status string, duration time.Duration) {
	labels := map[string]string{
		"endpoint": endpoint,
		"status":   status,
	}

	mm.collector.IncrementCounter(MetricPythonServiceRequestsTotal, labels)
	mm.collector.ObserveHistogram(MetricPythonServiceRequestDuration, duration.Seconds(), labels)

	if status != "200" {
		mm.collector.IncrementCounter(MetricPythonServiceErrorsTotal, labels)
	}
}

// RecordSystemMetrics records system-level metrics
func (mm *MetricsManager) RecordSystemMetrics() {
	// Record uptime
	uptime := time.Since(mm.startTime).Seconds()
	mm.collector.SetGauge(MetricSystemUptime, uptime, nil)

	// Record goroutines (simplified)
	mm.collector.SetGauge(MetricSystemGoroutines, float64(runtime.NumGoroutine()), nil)
}

// GetSystemMetrics returns system metrics
func (mm *MetricsManager) GetSystemMetrics() map[string]interface{} {
	uptime := time.Since(mm.startTime)

	return map[string]interface{}{
		"uptime_seconds": uptime.Seconds(),
		"uptime_human":   uptime.String(),
		"start_time":     mm.startTime,
		"goroutines":     runtime.NumGoroutine(),
	}
}

// GetMetricsSummary returns a summary of all metrics
func (mm *MetricsManager) GetMetricsSummary() map[string]interface{} {
	allMetrics := mm.collector.GetAllMetrics()

	summary := map[string]interface{}{
		"total_metrics": len(allMetrics),
		"system":        mm.GetSystemMetrics(),
		"metrics":       allMetrics,
	}

	// Group metrics by type
	byType := make(map[MetricType]int)
	for _, metric := range allMetrics {
		byType[metric.Type]++
	}
	summary["by_type"] = byType

	return summary
}

// Stop stops the metrics manager
func (mm *MetricsManager) Stop() {
	mm.collector.Stop()
}
