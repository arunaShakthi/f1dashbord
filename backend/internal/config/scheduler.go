package config

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

// SchedulerConfig represents the configuration for the scheduler
type SchedulerConfig struct {
	PythonServiceURL string                `json:"python_service_url"`
	Workers          int                   `json:"workers"`
	JobConfigs       map[string]*JobConfig `json:"job_configs"`
	QueueConfig      *QueueConfig          `json:"queue_config"`
	RetentionConfig  *RetentionConfig      `json:"retention_config"`
}

// JobConfig represents configuration for a specific job type
type JobConfig struct {
	Type       string                 `json:"type"`
	Schedule   string                 `json:"schedule"` // Cron expression
	Enabled    bool                   `json:"enabled"`
	Timeout    time.Duration          `json:"timeout"`
	RetryCount int                    `json:"retry_count"`
	Priority   int                    `json:"priority"`
	Parameters map[string]interface{} `json:"parameters"`
}

// QueueConfig represents configuration for the queue system
type QueueConfig struct {
	Workers         int           `json:"workers"`
	MaxQueueSize    int           `json:"max_queue_size"`
	ProcessTimeout  time.Duration `json:"process_timeout"`
	RetryDelay      time.Duration `json:"retry_delay"`
	CleanupInterval time.Duration `json:"cleanup_interval"`
}

// RetentionConfig represents configuration for data retention
type RetentionConfig struct {
	JobResultsRetention time.Duration `json:"job_results_retention"`
	QueueItemsRetention time.Duration `json:"queue_items_retention"`
	CleanupInterval     time.Duration `json:"cleanup_interval"`
}

// DefaultSchedulerConfig returns the default scheduler configuration
func DefaultSchedulerConfig() *SchedulerConfig {
	return &SchedulerConfig{
		PythonServiceURL: "http://localhost:5000",
		Workers:          3,
		JobConfigs: map[string]*JobConfig{
			"race_data": {
				Type:       "race_data",
				Schedule:   "0 */6 * * *", // Every 6 hours
				Enabled:    true,
				Timeout:    10 * time.Minute,
				RetryCount: 3,
				Priority:   5,
				Parameters: map[string]interface{}{
					"year": time.Now().Year(),
				},
			},
			"driver_data": {
				Type:       "driver_data",
				Schedule:   "0 */4 * * *", // Every 4 hours
				Enabled:    true,
				Timeout:    5 * time.Minute,
				RetryCount: 3,
				Priority:   4,
				Parameters: map[string]interface{}{
					"year": time.Now().Year(),
				},
			},
			"constructor_data": {
				Type:       "constructor_data",
				Schedule:   "0 */4 * * *", // Every 4 hours
				Enabled:    true,
				Timeout:    5 * time.Minute,
				RetryCount: 3,
				Priority:   4,
				Parameters: map[string]interface{}{
					"year": time.Now().Year(),
				},
			},
			"lap_times": {
				Type:       "lap_times",
				Schedule:   "0 */2 * * *", // Every 2 hours
				Enabled:    true,
				Timeout:    15 * time.Minute,
				RetryCount: 2,
				Priority:   3,
				Parameters: map[string]interface{}{
					"year": time.Now().Year(),
				},
			},
			"telemetry": {
				Type:       "telemetry",
				Schedule:   "0 */1 * * *", // Every hour
				Enabled:    true,
				Timeout:    20 * time.Minute,
				RetryCount: 2,
				Priority:   2,
				Parameters: map[string]interface{}{
					"year": time.Now().Year(),
				},
			},
			"historical": {
				Type:       "historical",
				Schedule:   "0 0 1 * *", // Monthly on 1st
				Enabled:    false,       // Disabled by default
				Timeout:    2 * time.Hour,
				RetryCount: 1,
				Priority:   1,
				Parameters: map[string]interface{}{
					"start_year": time.Now().Year() - 1,
					"end_year":   time.Now().Year(),
				},
			},
			"season_data": {
				Type:       "season_data",
				Schedule:   "0 0 * * 0", // Weekly on Sunday
				Enabled:    true,
				Timeout:    1 * time.Hour,
				RetryCount: 2,
				Priority:   6,
				Parameters: map[string]interface{}{
					"year":              time.Now().Year(),
					"include_telemetry": false,
				},
			},
		},
		QueueConfig: &QueueConfig{
			Workers:         3,
			MaxQueueSize:    1000,
			ProcessTimeout:  5 * time.Minute,
			RetryDelay:      30 * time.Second,
			CleanupInterval: 1 * time.Hour,
		},
		RetentionConfig: &RetentionConfig{
			JobResultsRetention: 24 * time.Hour,
			QueueItemsRetention: 7 * 24 * time.Hour,
			CleanupInterval:     1 * time.Hour,
		},
	}
}

// LoadSchedulerConfig loads scheduler configuration from file
func LoadSchedulerConfig(filename string) (*SchedulerConfig, error) {
	// Try to load from file first
	if _, err := os.Stat(filename); err == nil {
		data, err := os.ReadFile(filename)
		if err != nil {
			return nil, err
		}

		var config SchedulerConfig
		if err := json.Unmarshal(data, &config); err != nil {
			return nil, err
		}

		return &config, nil
	}

	// Return default config if file doesn't exist
	return DefaultSchedulerConfig(), nil
}

// SaveSchedulerConfig saves scheduler configuration to file
func SaveSchedulerConfig(config *SchedulerConfig, filename string) error {
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filename, data, 0644)
}

// UpdateJobConfig updates the configuration for a specific job type
func (c *SchedulerConfig) UpdateJobConfig(jobType string, config *JobConfig) {
	if c.JobConfigs == nil {
		c.JobConfigs = make(map[string]*JobConfig)
	}

	config.Type = jobType
	c.JobConfigs[jobType] = config
}

// GetJobConfig returns the configuration for a specific job type
func (c *SchedulerConfig) GetJobConfig(jobType string) *JobConfig {
	if c.JobConfigs == nil {
		return nil
	}

	return c.JobConfigs[jobType]
}

// EnableJob enables a job type
func (c *SchedulerConfig) EnableJob(jobType string) {
	if config := c.GetJobConfig(jobType); config != nil {
		config.Enabled = true
	}
}

// DisableJob disables a job type
func (c *SchedulerConfig) DisableJob(jobType string) {
	if config := c.GetJobConfig(jobType); config != nil {
		config.Enabled = false
	}
}

// IsJobEnabled checks if a job type is enabled
func (c *SchedulerConfig) IsJobEnabled(jobType string) bool {
	if config := c.GetJobConfig(jobType); config != nil {
		return config.Enabled
	}
	return false
}

// GetEnabledJobs returns all enabled job types
func (c *SchedulerConfig) GetEnabledJobs() []string {
	var enabled []string

	for jobType, config := range c.JobConfigs {
		if config.Enabled {
			enabled = append(enabled, jobType)
		}
	}

	return enabled
}

// Validate validates the scheduler configuration
func (c *SchedulerConfig) Validate() error {
	if c.PythonServiceURL == "" {
		return fmt.Errorf("python_service_url is required")
	}

	if c.Workers <= 0 {
		return fmt.Errorf("workers must be greater than 0")
	}

	if c.QueueConfig != nil {
		if c.QueueConfig.Workers <= 0 {
			return fmt.Errorf("queue workers must be greater than 0")
		}

		if c.QueueConfig.MaxQueueSize <= 0 {
			return fmt.Errorf("max_queue_size must be greater than 0")
		}
	}

	// Validate job configurations
	for jobType, config := range c.JobConfigs {
		if config.Type != jobType {
			return fmt.Errorf("job config type mismatch for %s", jobType)
		}

		if config.Schedule == "" {
			return fmt.Errorf("schedule is required for job %s", jobType)
		}

		if config.Timeout <= 0 {
			return fmt.Errorf("timeout must be greater than 0 for job %s", jobType)
		}

		if config.RetryCount < 0 {
			return fmt.Errorf("retry_count must be non-negative for job %s", jobType)
		}
	}

	return nil
}

// GetConfigSummary returns a summary of the configuration
func (c *SchedulerConfig) GetConfigSummary() map[string]interface{} {
	enabledJobs := c.GetEnabledJobs()

	summary := map[string]interface{}{
		"python_service_url": c.PythonServiceURL,
		"workers":            c.Workers,
		"total_job_types":    len(c.JobConfigs),
		"enabled_jobs":       enabledJobs,
		"enabled_job_count":  len(enabledJobs),
	}

	if c.QueueConfig != nil {
		summary["queue_workers"] = c.QueueConfig.Workers
		summary["max_queue_size"] = c.QueueConfig.MaxQueueSize
	}

	if c.RetentionConfig != nil {
		summary["job_retention"] = c.RetentionConfig.JobResultsRetention.String()
		summary["queue_retention"] = c.RetentionConfig.QueueItemsRetention.String()
	}

	return summary
}
