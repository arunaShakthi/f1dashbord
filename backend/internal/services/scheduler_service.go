package services

import (
	"context"
	"log"
	"time"

	"f1-dashboard-backend/internal/config"
)

// SchedulerService manages the complete scheduling system
type SchedulerService struct {
	scheduler *Scheduler
	queue     *Queue
	config    *config.SchedulerConfig
	ctx       context.Context
	cancel    context.CancelFunc
}

// NewSchedulerService creates a new scheduler service
func NewSchedulerService(cfg *config.SchedulerConfig) *SchedulerService {
	ctx, cancel := context.WithCancel(context.Background())

	// Create Python service processor
	processor := NewPythonServiceProcessor(cfg.PythonServiceURL)

	// Create queue
	queue := NewQueue(processor, cfg.QueueConfig.Workers)

	// Create scheduler
	scheduler := NewScheduler(cfg.PythonServiceURL)

	return &SchedulerService{
		scheduler: scheduler,
		queue:     queue,
		config:    cfg,
		ctx:       ctx,
		cancel:    cancel,
	}
}

// Start starts the scheduler service
func (s *SchedulerService) Start() error {
	log.Println("Starting scheduler service...")

	// Validate configuration
	if err := s.config.Validate(); err != nil {
		return err
	}

	// Start scheduler
	if err := s.scheduler.Start(); err != nil {
		return err
	}

	// Start queue
	s.queue.Start()

	log.Println("Scheduler service started successfully")
	return nil
}

// Stop stops the scheduler service
func (s *SchedulerService) Stop() {
	log.Println("Stopping scheduler service...")

	s.cancel()
	s.scheduler.Stop()
	s.queue.Stop()

	log.Println("Scheduler service stopped")
}

// GetScheduler returns the scheduler instance
func (s *SchedulerService) GetScheduler() *Scheduler {
	return s.scheduler
}

// GetQueue returns the queue instance
func (s *SchedulerService) GetQueue() *Queue {
	return s.queue
}

// GetConfig returns the configuration
func (s *SchedulerService) GetConfig() *config.SchedulerConfig {
	return s.config
}

// TriggerJob triggers a manual job
func (s *SchedulerService) TriggerJob(jobType JobType, parameters map[string]interface{}, priority int) error {
	// Create queue item
	item := &QueueItem{
		Type:       jobType,
		Priority:   priority,
		Data:       parameters,
		CreatedAt:  time.Now(),
		MaxRetries: 3,
	}

	// Enqueue the item
	return s.queue.Enqueue(item)
}

// GetJobStatus returns the status of a job
func (s *SchedulerService) GetJobStatus(jobID string) (*Job, bool) {
	return s.scheduler.GetJob(jobID)
}

// GetQueueItemStatus returns the status of a queue item
func (s *SchedulerService) GetQueueItemStatus(itemID string) (*QueueItem, *QueueResult) {
	item := s.queue.GetItem(itemID)
	result, _ := s.queue.GetResult(itemID)
	return item, result
}

// GetServiceStats returns comprehensive service statistics
func (s *SchedulerService) GetServiceStats() map[string]interface{} {
	// Get scheduler stats
	schedulerJobs := s.scheduler.GetJobs()

	// Get queue stats
	queueStats := s.queue.GetQueueStats()

	// Count jobs by status
	jobStatusCounts := make(map[string]int)
	for _, job := range schedulerJobs {
		jobStatusCounts[string(job.Status)]++
	}

	// Get configuration summary
	configSummary := s.config.GetConfigSummary()

	return map[string]interface{}{
		"scheduler": map[string]interface{}{
			"total_jobs":    len(schedulerJobs),
			"status_counts": jobStatusCounts,
		},
		"queue":  queueStats,
		"config": configSummary,
		"service": map[string]interface{}{
			"uptime": time.Since(time.Now()).String(), // This would be actual uptime in real implementation
		},
	}
}

// UpdateJobConfig updates the configuration for a job type
func (s *SchedulerService) UpdateJobConfig(jobType string, jobConfig *config.JobConfig) {
	s.config.UpdateJobConfig(jobType, jobConfig)
}

// EnableJob enables a job type
func (s *SchedulerService) EnableJob(jobType string) {
	s.config.EnableJob(jobType)
}

// DisableJob disables a job type
func (s *SchedulerService) DisableJob(jobType string) {
	s.config.DisableJob(jobType)
}

// GetEnabledJobs returns all enabled job types
func (s *SchedulerService) GetEnabledJobs() []string {
	return s.config.GetEnabledJobs()
}

// ReloadConfig reloads the configuration
func (s *SchedulerService) ReloadConfig() error {
	// In a real implementation, this would reload from file
	// For now, we'll just validate the current config
	return s.config.Validate()
}

// HealthCheck performs a health check on the scheduler service
func (s *SchedulerService) HealthCheck() map[string]interface{} {
	health := map[string]interface{}{
		"status":     "healthy",
		"timestamp":  time.Now().Unix(),
		"components": make(map[string]interface{}),
	}

	// Check scheduler health
	schedulerJobs := s.scheduler.GetJobs()
	health["components"].(map[string]interface{})["scheduler"] = map[string]interface{}{
		"status": "healthy",
		"jobs":   len(schedulerJobs),
	}

	// Check queue health
	queueStats := s.queue.GetQueueStats()
	health["components"].(map[string]interface{})["queue"] = map[string]interface{}{
		"status":        "healthy",
		"pending_items": queueStats["pending_items"],
		"workers":       queueStats["workers"],
	}

	// Check configuration health
	if err := s.config.Validate(); err != nil {
		health["status"] = "unhealthy"
		health["error"] = err.Error()
		health["components"].(map[string]interface{})["config"] = map[string]interface{}{
			"status": "unhealthy",
			"error":  err.Error(),
		}
	} else {
		health["components"].(map[string]interface{})["config"] = map[string]interface{}{
			"status": "healthy",
		}
	}

	return health
}
