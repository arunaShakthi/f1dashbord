package alerting

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"
)

// AlertLevel represents the severity level of an alert
type AlertLevel string

const (
	AlertLevelInfo     AlertLevel = "info"
	AlertLevelWarning  AlertLevel = "warning"
	AlertLevelError    AlertLevel = "error"
	AlertLevelCritical AlertLevel = "critical"
)

// AlertStatus represents the status of an alert
type AlertStatus string

const (
	AlertStatusActive     AlertStatus = "active"
	AlertStatusResolved   AlertStatus = "resolved"
	AlertStatusSuppressed AlertStatus = "suppressed"
)

// Alert represents a single alert
type Alert struct {
	ID          string                 `json:"id"`
	Title       string                 `json:"title"`
	Description string                 `json:"description"`
	Level       AlertLevel             `json:"level"`
	Status      AlertStatus            `json:"status"`
	Source      string                 `json:"source"`
	Component   string                 `json:"component"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
	ResolvedAt  *time.Time             `json:"resolved_at,omitempty"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
	Labels      map[string]string      `json:"labels,omitempty"`
	Annotations map[string]string      `json:"annotations,omitempty"`
}

// AlertRule represents a rule for generating alerts
type AlertRule struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Condition   string                 `json:"condition"`
	Level       AlertLevel             `json:"level"`
	Source      string                 `json:"source"`
	Component   string                 `json:"component"`
	Enabled     bool                   `json:"enabled"`
	Cooldown    time.Duration          `json:"cooldown"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
}

// AlertNotifier represents an alert notification channel
type AlertNotifier interface {
	Notify(ctx context.Context, alert *Alert) error
}

// AlertManager manages alerts and notifications
type AlertManager struct {
	alerts    map[string]*Alert
	rules     map[string]*AlertRule
	notifiers []AlertNotifier
	mu        sync.RWMutex
	ctx       context.Context
	cancel    context.CancelFunc
}

// NewAlertManager creates a new alert manager
func NewAlertManager() *AlertManager {
	ctx, cancel := context.WithCancel(context.Background())

	manager := &AlertManager{
		alerts:    make(map[string]*Alert),
		rules:     make(map[string]*AlertRule),
		notifiers: make([]AlertNotifier, 0),
		ctx:       ctx,
		cancel:    cancel,
	}

	// Start background cleanup
	go manager.cleanup()

	return manager
}

// AddNotifier adds a notification channel
func (am *AlertManager) AddNotifier(notifier AlertNotifier) {
	am.mu.Lock()
	defer am.mu.Unlock()
	am.notifiers = append(am.notifiers, notifier)
}

// AddRule adds an alert rule
func (am *AlertManager) AddRule(rule *AlertRule) {
	am.mu.Lock()
	defer am.mu.Unlock()
	am.rules[rule.ID] = rule
}

// CreateAlert creates a new alert
func (am *AlertManager) CreateAlert(alert *Alert) error {
	am.mu.Lock()
	defer am.mu.Unlock()

	// Check if alert already exists
	if existing, exists := am.alerts[alert.ID]; exists {
		if existing.Status == AlertStatusActive {
			// Update existing alert
			existing.UpdatedAt = time.Now()
			existing.Metadata = alert.Metadata
			existing.Labels = alert.Labels
			existing.Annotations = alert.Annotations
			return nil
		}
	}

	// Set timestamps
	now := time.Now()
	alert.CreatedAt = now
	alert.UpdatedAt = now

	// Store alert
	am.alerts[alert.ID] = alert

	// Send notifications
	go am.notifyAlert(alert)

	return nil
}

// ResolveAlert resolves an alert
func (am *AlertManager) ResolveAlert(alertID string) error {
	am.mu.Lock()
	defer am.mu.Unlock()

	alert, exists := am.alerts[alertID]
	if !exists {
		return fmt.Errorf("alert %s not found", alertID)
	}

	if alert.Status == AlertStatusResolved {
		return nil
	}

	now := time.Now()
	alert.Status = AlertStatusResolved
	alert.UpdatedAt = now
	alert.ResolvedAt = &now

	// Send resolution notification
	go am.notifyAlert(alert)

	return nil
}

// GetAlert retrieves an alert by ID
func (am *AlertManager) GetAlert(alertID string) (*Alert, bool) {
	am.mu.RLock()
	defer am.mu.RUnlock()

	alert, exists := am.alerts[alertID]
	return alert, exists
}

// GetAlerts returns all alerts
func (am *AlertManager) GetAlerts() map[string]*Alert {
	am.mu.RLock()
	defer am.mu.RUnlock()

	alerts := make(map[string]*Alert)
	for id, alert := range am.alerts {
		alerts[id] = alert
	}

	return alerts
}

// GetActiveAlerts returns all active alerts
func (am *AlertManager) GetActiveAlerts() map[string]*Alert {
	am.mu.RLock()
	defer am.mu.RUnlock()

	alerts := make(map[string]*Alert)
	for id, alert := range am.alerts {
		if alert.Status == AlertStatusActive {
			alerts[id] = alert
		}
	}

	return alerts
}

// GetAlertsByLevel returns alerts filtered by level
func (am *AlertManager) GetAlertsByLevel(level AlertLevel) map[string]*Alert {
	am.mu.RLock()
	defer am.mu.RUnlock()

	alerts := make(map[string]*Alert)
	for id, alert := range am.alerts {
		if alert.Level == level {
			alerts[id] = alert
		}
	}

	return alerts
}

// GetAlertsByComponent returns alerts filtered by component
func (am *AlertManager) GetAlertsByComponent(component string) map[string]*Alert {
	am.mu.RLock()
	defer am.mu.RUnlock()

	alerts := make(map[string]*Alert)
	for id, alert := range am.alerts {
		if alert.Component == component {
			alerts[id] = alert
		}
	}

	return alerts
}

// notifyAlert sends notifications for an alert
func (am *AlertManager) notifyAlert(alert *Alert) {
	am.mu.RLock()
	notifiers := make([]AlertNotifier, len(am.notifiers))
	copy(notifiers, am.notifiers)
	am.mu.RUnlock()

	for _, notifier := range notifiers {
		if err := notifier.Notify(am.ctx, alert); err != nil {
			// Log error but continue with other notifiers
			fmt.Printf("Failed to send alert notification: %v\n", err)
		}
	}
}

// cleanup removes old resolved alerts
func (am *AlertManager) cleanup() {
	ticker := time.NewTicker(1 * time.Hour)
	defer ticker.Stop()

	for {
		select {
		case <-am.ctx.Done():
			return
		case <-ticker.C:
			am.cleanupOldAlerts()
		}
	}
}

// cleanupOldAlerts removes resolved alerts older than 24 hours
func (am *AlertManager) cleanupOldAlerts() {
	am.mu.Lock()
	defer am.mu.Unlock()

	cutoff := time.Now().Add(-24 * time.Hour)

	for id, alert := range am.alerts {
		if alert.Status == AlertStatusResolved && alert.ResolvedAt != nil && alert.ResolvedAt.Before(cutoff) {
			delete(am.alerts, id)
		}
	}
}

// Stop stops the alert manager
func (am *AlertManager) Stop() {
	am.cancel()
}

// ConsoleNotifier implements AlertNotifier for console output
type ConsoleNotifier struct{}

// NewConsoleNotifier creates a new console notifier
func NewConsoleNotifier() *ConsoleNotifier {
	return &ConsoleNotifier{}
}

// Notify sends alert to console
func (cn *ConsoleNotifier) Notify(ctx context.Context, alert *Alert) error {
	status := "ACTIVE"
	if alert.Status == AlertStatusResolved {
		status = "RESOLVED"
	}

	fmt.Printf("[%s] %s - %s: %s\n",
		status,
		alert.Level,
		alert.Title,
		alert.Description)

	if alert.Metadata != nil {
		metadata, _ := json.Marshal(alert.Metadata)
		fmt.Printf("  Metadata: %s\n", string(metadata))
	}

	return nil
}

// EmailNotifier implements AlertNotifier for email notifications
type EmailNotifier struct {
	SMTPHost  string
	SMTPPort  int
	Username  string
	Password  string
	FromEmail string
	ToEmails  []string
}

// NewEmailNotifier creates a new email notifier
func NewEmailNotifier(smtpHost string, smtpPort int, username, password, fromEmail string, toEmails []string) *EmailNotifier {
	return &EmailNotifier{
		SMTPHost:  smtpHost,
		SMTPPort:  smtpPort,
		Username:  username,
		Password:  password,
		FromEmail: fromEmail,
		ToEmails:  toEmails,
	}
}

// Notify sends alert via email
func (en *EmailNotifier) Notify(ctx context.Context, alert *Alert) error {
	// This is a simplified implementation
	// In a real implementation, you'd use an SMTP library

	subject := fmt.Sprintf("[%s] %s", alert.Level, alert.Title)
	body := fmt.Sprintf("Alert: %s\nDescription: %s\nComponent: %s\nTime: %s",
		alert.Title,
		alert.Description,
		alert.Component,
		alert.CreatedAt.Format(time.RFC3339))

	// For now, just log the email
	fmt.Printf("EMAIL ALERT:\nTo: %v\nSubject: %s\nBody: %s\n",
		en.ToEmails, subject, body)

	return nil
}

// WebhookNotifier implements AlertNotifier for webhook notifications
type WebhookNotifier struct {
	URL     string
	Headers map[string]string
}

// NewWebhookNotifier creates a new webhook notifier
func NewWebhookNotifier(url string, headers map[string]string) *WebhookNotifier {
	return &WebhookNotifier{
		URL:     url,
		Headers: headers,
	}
}

// Notify sends alert via webhook
func (wn *WebhookNotifier) Notify(ctx context.Context, alert *Alert) error {
	// This is a simplified implementation
	// In a real implementation, you'd use an HTTP client

	alertJSON, err := json.Marshal(alert)
	if err != nil {
		return err
	}

	fmt.Printf("WEBHOOK ALERT to %s:\n%s\n", wn.URL, string(alertJSON))

	return nil
}

// Predefined alert rules
var (
	// Database alert rules
	DatabaseConnectionRule = &AlertRule{
		ID:          "database_connection",
		Name:        "Database Connection Failed",
		Description: "Database connection has failed",
		Condition:   "database_connection_error",
		Level:       AlertLevelCritical,
		Source:      "database",
		Component:   "database",
		Enabled:     true,
		Cooldown:    5 * time.Minute,
	}

	DatabaseQueryRule = &AlertRule{
		ID:          "database_query_slow",
		Name:        "Slow Database Query",
		Description: "Database query is taking too long",
		Condition:   "database_query_duration > 5s",
		Level:       AlertLevelWarning,
		Source:      "database",
		Component:   "database",
		Enabled:     true,
		Cooldown:    10 * time.Minute,
	}

	// Redis alert rules
	RedisConnectionRule = &AlertRule{
		ID:          "redis_connection",
		Name:        "Redis Connection Failed",
		Description: "Redis connection has failed",
		Condition:   "redis_connection_error",
		Level:       AlertLevelError,
		Source:      "redis",
		Component:   "redis",
		Enabled:     true,
		Cooldown:    5 * time.Minute,
	}

	// Scheduler alert rules
	SchedulerJobFailedRule = &AlertRule{
		ID:          "scheduler_job_failed",
		Name:        "Scheduler Job Failed",
		Description: "A scheduled job has failed",
		Condition:   "scheduler_job_status = failed",
		Level:       AlertLevelError,
		Source:      "scheduler",
		Component:   "scheduler",
		Enabled:     true,
		Cooldown:    15 * time.Minute,
	}

	// Python service alert rules
	PythonServiceRule = &AlertRule{
		ID:          "python_service_unavailable",
		Name:        "Python Service Unavailable",
		Description: "Python data service is not responding",
		Condition:   "python_service_error",
		Level:       AlertLevelCritical,
		Source:      "python_service",
		Component:   "python_service",
		Enabled:     true,
		Cooldown:    5 * time.Minute,
	}

	// System alert rules
	HighMemoryUsageRule = &AlertRule{
		ID:          "high_memory_usage",
		Name:        "High Memory Usage",
		Description: "System memory usage is high",
		Condition:   "memory_usage > 80%",
		Level:       AlertLevelWarning,
		Source:      "system",
		Component:   "system",
		Enabled:     true,
		Cooldown:    30 * time.Minute,
	}

	HighCPUUsageRule = &AlertRule{
		ID:          "high_cpu_usage",
		Name:        "High CPU Usage",
		Description: "System CPU usage is high",
		Condition:   "cpu_usage > 90%",
		Level:       AlertLevelWarning,
		Source:      "system",
		Component:   "system",
		Enabled:     true,
		Cooldown:    30 * time.Minute,
	}
)

// AlertSummary represents a summary of alerts
type AlertSummary struct {
	TotalAlerts    int                 `json:"total_alerts"`
	ActiveAlerts   int                 `json:"active_alerts"`
	ResolvedAlerts int                 `json:"resolved_alerts"`
	ByLevel        map[AlertLevel]int  `json:"by_level"`
	ByComponent    map[string]int      `json:"by_component"`
	ByStatus       map[AlertStatus]int `json:"by_status"`
}

// GetAlertSummary returns a summary of all alerts
func (am *AlertManager) GetAlertSummary() *AlertSummary {
	am.mu.RLock()
	defer am.mu.RUnlock()

	summary := &AlertSummary{
		ByLevel:     make(map[AlertLevel]int),
		ByComponent: make(map[string]int),
		ByStatus:    make(map[AlertStatus]int),
	}

	for _, alert := range am.alerts {
		summary.TotalAlerts++

		if alert.Status == AlertStatusActive {
			summary.ActiveAlerts++
		} else if alert.Status == AlertStatusResolved {
			summary.ResolvedAlerts++
		}

		summary.ByLevel[alert.Level]++
		summary.ByComponent[alert.Component]++
		summary.ByStatus[alert.Status]++
	}

	return summary
}
