package health

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

// HealthStatus represents the health status of a component
type HealthStatus string

const (
	StatusHealthy   HealthStatus = "healthy"
	StatusUnhealthy HealthStatus = "unhealthy"
	StatusDegraded  HealthStatus = "degraded"
	StatusUnknown   HealthStatus = "unknown"
)

// ComponentHealth represents the health of a single component
type ComponentHealth struct {
	Name        string                 `json:"name"`
	Status      HealthStatus           `json:"status"`
	Message     string                 `json:"message,omitempty"`
	Details     map[string]interface{} `json:"details,omitempty"`
	LastChecked time.Time              `json:"last_checked"`
	Duration    time.Duration          `json:"duration"`
	Error       string                 `json:"error,omitempty"`
}

// HealthCheck represents a health check function
type HealthCheck func(ctx context.Context) *ComponentHealth

// HealthChecker manages health checks for all components
type HealthChecker struct {
	checks    map[string]HealthCheck
	timeout   time.Duration
	mu        sync.RWMutex
	startTime time.Time
}

// NewHealthChecker creates a new health checker
func NewHealthChecker(timeout time.Duration) *HealthChecker {
	return &HealthChecker{
		checks:    make(map[string]HealthCheck),
		timeout:   timeout,
		startTime: time.Now(),
	}
}

// AddCheck adds a health check for a component
func (hc *HealthChecker) AddCheck(name string, check HealthCheck) {
	hc.mu.Lock()
	defer hc.mu.Unlock()
	hc.checks[name] = check
}

// CheckAll performs all health checks
func (hc *HealthChecker) CheckAll(ctx context.Context) map[string]*ComponentHealth {
	hc.mu.RLock()
	checks := make(map[string]HealthCheck)
	for name, check := range hc.checks {
		checks[name] = check
	}
	hc.mu.RUnlock()

	results := make(map[string]*ComponentHealth)
	var wg sync.WaitGroup
	var mu sync.Mutex

	for name, check := range checks {
		wg.Add(1)
		go func(name string, check HealthCheck) {
			defer wg.Done()

			// Create context with timeout
			checkCtx, cancel := context.WithTimeout(ctx, hc.timeout)
			defer cancel()

			start := time.Now()
			result := check(checkCtx)
			duration := time.Since(start)

			if result != nil {
				result.Duration = duration
				result.LastChecked = time.Now()
			} else {
				result = &ComponentHealth{
					Name:        name,
					Status:      StatusUnknown,
					Message:     "Health check returned nil",
					LastChecked: time.Now(),
					Duration:    duration,
				}
			}

			mu.Lock()
			results[name] = result
			mu.Unlock()
		}(name, check)
	}

	wg.Wait()
	return results
}

// CheckComponent performs a health check for a specific component
func (hc *HealthChecker) CheckComponent(ctx context.Context, name string) *ComponentHealth {
	hc.mu.RLock()
	check, exists := hc.checks[name]
	hc.mu.RUnlock()

	if !exists {
		return &ComponentHealth{
			Name:        name,
			Status:      StatusUnknown,
			Message:     "Health check not found",
			LastChecked: time.Now(),
		}
	}

	checkCtx, cancel := context.WithTimeout(ctx, hc.timeout)
	defer cancel()

	start := time.Now()
	result := check(checkCtx)
	duration := time.Since(start)

	if result != nil {
		result.Duration = duration
		result.LastChecked = time.Now()
	} else {
		result = &ComponentHealth{
			Name:        name,
			Status:      StatusUnknown,
			Message:     "Health check returned nil",
			LastChecked: time.Now(),
			Duration:    duration,
		}
	}

	return result
}

// GetOverallStatus returns the overall health status
func (hc *HealthChecker) GetOverallStatus(results map[string]*ComponentHealth) HealthStatus {
	if len(results) == 0 {
		return StatusUnknown
	}

	hasUnhealthy := false
	hasDegraded := false

	for _, result := range results {
		switch result.Status {
		case StatusUnhealthy:
			hasUnhealthy = true
		case StatusDegraded:
			hasDegraded = true
		}
	}

	if hasUnhealthy {
		return StatusUnhealthy
	}
	if hasDegraded {
		return StatusDegraded
	}
	return StatusHealthy
}

// GetUptime returns the uptime of the health checker
func (hc *HealthChecker) GetUptime() time.Duration {
	return time.Since(hc.startTime)
}

// Database health check
func NewDatabaseHealthCheck(db *sql.DB) HealthCheck {
	return func(ctx context.Context) *ComponentHealth {
		if db == nil {
			return &ComponentHealth{
				Name:    "database",
				Status:  StatusUnhealthy,
				Message: "Database connection is nil",
			}
		}

		// Test connection with a simple query
		var result int
		err := db.QueryRowContext(ctx, "SELECT 1").Scan(&result)
		if err != nil {
			return &ComponentHealth{
				Name:    "database",
				Status:  StatusUnhealthy,
				Message: "Database connection failed",
				Error:   err.Error(),
			}
		}

		// Get connection stats
		stats := db.Stats()
		details := map[string]interface{}{
			"open_connections":     stats.OpenConnections,
			"in_use":               stats.InUse,
			"idle":                 stats.Idle,
			"wait_count":           stats.WaitCount,
			"wait_duration":        stats.WaitDuration.String(),
			"max_idle_closed":      stats.MaxIdleClosed,
			"max_idle_time_closed": stats.MaxIdleTimeClosed,
			"max_lifetime_closed":  stats.MaxLifetimeClosed,
		}

		return &ComponentHealth{
			Name:    "database",
			Status:  StatusHealthy,
			Message: "Database connection is healthy",
			Details: details,
		}
	}
}

// Redis health check
func NewRedisHealthCheck(client *redis.Client) HealthCheck {
	return func(ctx context.Context) *ComponentHealth {
		if client == nil {
			return &ComponentHealth{
				Name:    "redis",
				Status:  StatusUnhealthy,
				Message: "Redis client is nil",
			}
		}

		// Test connection with ping
		err := client.Ping(ctx).Err()
		if err != nil {
			return &ComponentHealth{
				Name:    "redis",
				Status:  StatusUnhealthy,
				Message: "Redis connection failed",
				Error:   err.Error(),
			}
		}

		// Get Redis info
		info, err := client.Info(ctx).Result()
		if err != nil {
			return &ComponentHealth{
				Name:    "redis",
				Status:  StatusDegraded,
				Message: "Redis connection is healthy but info retrieval failed",
				Error:   err.Error(),
			}
		}

		details := map[string]interface{}{
			"info": info,
		}

		return &ComponentHealth{
			Name:    "redis",
			Status:  StatusHealthy,
			Message: "Redis connection is healthy",
			Details: details,
		}
	}
}

// HTTP health check
func NewHTTPHealthCheck(url string, client *http.Client) HealthCheck {
	return func(ctx context.Context) *ComponentHealth {
		if client == nil {
			client = &http.Client{Timeout: 5 * time.Second}
		}

		req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
		if err != nil {
			return &ComponentHealth{
				Name:    "http_service",
				Status:  StatusUnhealthy,
				Message: "Failed to create HTTP request",
				Error:   err.Error(),
			}
		}

		resp, err := client.Do(req)
		if err != nil {
			return &ComponentHealth{
				Name:    "http_service",
				Status:  StatusUnhealthy,
				Message: "HTTP request failed",
				Error:   err.Error(),
			}
		}
		defer resp.Body.Close()

		details := map[string]interface{}{
			"url":         url,
			"status_code": resp.StatusCode,
			"headers":     resp.Header,
		}

		status := StatusHealthy
		message := "HTTP service is healthy"
		if resp.StatusCode >= 400 {
			status = StatusUnhealthy
			message = "HTTP service returned error status"
		} else if resp.StatusCode >= 300 {
			status = StatusDegraded
			message = "HTTP service returned redirect status"
		}

		return &ComponentHealth{
			Name:    "http_service",
			Status:  status,
			Message: message,
			Details: details,
		}
	}
}

// System health check
func NewSystemHealthCheck() HealthCheck {
	return func(ctx context.Context) *ComponentHealth {
		// This is a simplified system health check
		// In a real implementation, you'd check memory, CPU, disk, etc.

		details := map[string]interface{}{
			"uptime": time.Since(time.Now()).String(), // This would be actual uptime
		}

		return &ComponentHealth{
			Name:    "system",
			Status:  StatusHealthy,
			Message: "System is healthy",
			Details: details,
		}
	}
}

// HealthResponse represents the response from a health check
type HealthResponse struct {
	Status     HealthStatus                `json:"status"`
	Timestamp  time.Time                   `json:"timestamp"`
	Uptime     string                      `json:"uptime"`
	Version    string                      `json:"version,omitempty"`
	Components map[string]*ComponentHealth `json:"components"`
	Summary    map[string]int              `json:"summary"`
}

// NewHealthResponse creates a new health response
func NewHealthResponse(checker *HealthChecker, results map[string]*ComponentHealth, version string) *HealthResponse {
	overallStatus := checker.GetOverallStatus(results)

	// Count statuses
	summary := make(map[string]int)
	for _, result := range results {
		summary[string(result.Status)]++
	}

	return &HealthResponse{
		Status:     overallStatus,
		Timestamp:  time.Now(),
		Uptime:     checker.GetUptime().String(),
		Version:    version,
		Components: results,
		Summary:    summary,
	}
}

// ToJSON converts the health response to JSON
func (hr *HealthResponse) ToJSON() ([]byte, error) {
	return json.Marshal(hr)
}

// HealthHandler handles health check HTTP requests
type HealthHandler struct {
	checker *HealthChecker
	version string
}

// NewHealthHandler creates a new health handler
func NewHealthHandler(checker *HealthChecker, version string) *HealthHandler {
	return &HealthHandler{
		checker: checker,
		version: version,
	}
}

// HealthCheck handles the health check endpoint
func (hh *HealthHandler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	results := hh.checker.CheckAll(ctx)
	response := NewHealthResponse(hh.checker, results, hh.version)

	w.Header().Set("Content-Type", "application/json")

	// Set status code based on overall health
	switch response.Status {
	case StatusHealthy:
		w.WriteHeader(http.StatusOK)
	case StatusDegraded:
		w.WriteHeader(http.StatusOK) // Still OK but degraded
	case StatusUnhealthy:
		w.WriteHeader(http.StatusServiceUnavailable)
	default:
		w.WriteHeader(http.StatusInternalServerError)
	}

	jsonBytes, err := response.ToJSON()
	if err != nil {
		http.Error(w, "Failed to marshal health response", http.StatusInternalServerError)
		return
	}

	w.Write(jsonBytes)
}

// ReadinessCheck handles the readiness check endpoint
func (hh *HealthHandler) ReadinessCheck(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	results := hh.checker.CheckAll(ctx)

	// For readiness, we only check critical components
	criticalComponents := []string{"database", "redis"}
	allReady := true

	for _, component := range criticalComponents {
		if result, exists := results[component]; exists {
			if result.Status != StatusHealthy {
				allReady = false
				break
			}
		} else {
			allReady = false
			break
		}
	}

	if allReady {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Ready"))
	} else {
		w.WriteHeader(http.StatusServiceUnavailable)
		w.Write([]byte("Not ready"))
	}
}

// LivenessCheck handles the liveness check endpoint
func (hh *HealthHandler) LivenessCheck(w http.ResponseWriter, r *http.Request) {
	// Liveness check is simple - if the service is running, it's alive
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Alive"))
}
