package services

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/robfig/cron/v3"
)

// JobType represents different types of data update jobs
type JobType string

const (
	JobTypeRaceData    JobType = "race_data"
	JobTypeDriverData  JobType = "driver_data"
	JobTypeConstructor JobType = "constructor_data"
	JobTypeLapTimes    JobType = "lap_times"
	JobTypeTelemetry   JobType = "telemetry"
	JobTypeHistorical  JobType = "historical"
	JobTypeSeasonData  JobType = "season_data"
)

// JobStatus represents the status of a job
type JobStatus string

const (
	JobStatusPending   JobStatus = "pending"
	JobStatusRunning   JobStatus = "running"
	JobStatusCompleted JobStatus = "completed"
	JobStatusFailed    JobStatus = "failed"
	JobStatusCancelled JobStatus = "cancelled"
)

// Job represents a scheduled job
type Job struct {
	ID          string                 `json:"id"`
	Type        JobType                `json:"type"`
	Status      JobStatus              `json:"status"`
	Parameters  map[string]interface{} `json:"parameters"`
	CreatedAt   time.Time              `json:"created_at"`
	StartedAt   *time.Time             `json:"started_at,omitempty"`
	CompletedAt *time.Time             `json:"completed_at,omitempty"`
	Error       string                 `json:"error,omitempty"`
	Result      map[string]interface{} `json:"result,omitempty"`
}

// JobConfig represents configuration for a job type
type JobConfig struct {
	Type       JobType                `json:"type"`
	Schedule   string                 `json:"schedule"` // Cron expression
	Enabled    bool                   `json:"enabled"`
	Timeout    time.Duration          `json:"timeout"`
	RetryCount int                    `json:"retry_count"`
	Parameters map[string]interface{} `json:"parameters"`
}

// Scheduler manages scheduled jobs
type Scheduler struct {
	cron        *cron.Cron
	jobs        map[string]*Job
	jobsMutex   sync.RWMutex
	configs     map[JobType]*JobConfig
	configMutex sync.RWMutex
	pythonURL   string
	httpClient  *http.Client
	ctx         context.Context
	cancel      context.CancelFunc
}

// NewScheduler creates a new scheduler instance
func NewScheduler(pythonURL string) *Scheduler {
	ctx, cancel := context.WithCancel(context.Background())

	return &Scheduler{
		cron:       cron.New(cron.WithLocation(time.UTC)),
		jobs:       make(map[string]*Job),
		configs:    make(map[JobType]*JobConfig),
		pythonURL:  pythonURL,
		httpClient: &http.Client{Timeout: 30 * time.Second},
		ctx:        ctx,
		cancel:     cancel,
	}
}

// Start starts the scheduler
func (s *Scheduler) Start() error {
	log.Println("Starting job scheduler...")

	// Load default configurations
	s.loadDefaultConfigs()

	// Start the cron scheduler
	s.cron.Start()

	// Start background job processor
	go s.processJobs()

	log.Println("Job scheduler started successfully")
	return nil
}

// Stop stops the scheduler
func (s *Scheduler) Stop() {
	log.Println("Stopping job scheduler...")

	s.cancel()
	s.cron.Stop()

	log.Println("Job scheduler stopped")
}

// loadDefaultConfigs loads default job configurations
func (s *Scheduler) loadDefaultConfigs() {
	defaultConfigs := map[JobType]*JobConfig{
		JobTypeRaceData: {
			Type:       JobTypeRaceData,
			Schedule:   "0 */6 * * *", // Every 6 hours
			Enabled:    true,
			Timeout:    10 * time.Minute,
			RetryCount: 3,
			Parameters: map[string]interface{}{
				"year": time.Now().Year(),
			},
		},
		JobTypeDriverData: {
			Type:       JobTypeDriverData,
			Schedule:   "0 */4 * * *", // Every 4 hours
			Enabled:    true,
			Timeout:    5 * time.Minute,
			RetryCount: 3,
			Parameters: map[string]interface{}{
				"year": time.Now().Year(),
			},
		},
		JobTypeConstructor: {
			Type:       JobTypeConstructor,
			Schedule:   "0 */4 * * *", // Every 4 hours
			Enabled:    true,
			Timeout:    5 * time.Minute,
			RetryCount: 3,
			Parameters: map[string]interface{}{
				"year": time.Now().Year(),
			},
		},
		JobTypeLapTimes: {
			Type:       JobTypeLapTimes,
			Schedule:   "0 */2 * * *", // Every 2 hours
			Enabled:    true,
			Timeout:    15 * time.Minute,
			RetryCount: 2,
			Parameters: map[string]interface{}{
				"year": time.Now().Year(),
			},
		},
		JobTypeTelemetry: {
			Type:       JobTypeTelemetry,
			Schedule:   "0 */1 * * *", // Every hour
			Enabled:    true,
			Timeout:    20 * time.Minute,
			RetryCount: 2,
			Parameters: map[string]interface{}{
				"year": time.Now().Year(),
			},
		},
		JobTypeHistorical: {
			Type:       JobTypeHistorical,
			Schedule:   "0 0 1 * *", // Monthly on 1st
			Enabled:    false,       // Disabled by default
			Timeout:    2 * time.Hour,
			RetryCount: 1,
			Parameters: map[string]interface{}{
				"start_year": time.Now().Year() - 1,
				"end_year":   time.Now().Year(),
			},
		},
	}

	s.configMutex.Lock()
	defer s.configMutex.Unlock()

	for jobType, config := range defaultConfigs {
		s.configs[jobType] = config
		s.scheduleJob(config)
	}
}

// scheduleJob schedules a job based on configuration
func (s *Scheduler) scheduleJob(config *JobConfig) {
	if !config.Enabled {
		return
	}

	_, err := s.cron.AddFunc(config.Schedule, func() {
		s.executeJob(config)
	})

	if err != nil {
		log.Printf("Failed to schedule job %s: %v", config.Type, err)
	} else {
		log.Printf("Scheduled job %s with schedule %s", config.Type, config.Schedule)
	}
}

// executeJob executes a job
func (s *Scheduler) executeJob(config *JobConfig) {
	jobID := fmt.Sprintf("%s_%d", config.Type, time.Now().Unix())

	job := &Job{
		ID:         jobID,
		Type:       config.Type,
		Status:     JobStatusPending,
		Parameters: config.Parameters,
		CreatedAt:  time.Now(),
	}

	s.addJob(job)

	// Execute the job
	s.runJob(job, config)
}

// runJob runs a specific job
func (s *Scheduler) runJob(job *Job, config *JobConfig) {
	s.updateJobStatus(job.ID, JobStatusRunning)
	now := time.Now()
	job.StartedAt = &now

	ctx, cancel := context.WithTimeout(s.ctx, config.Timeout)
	defer cancel()

	// Execute based on job type
	var result map[string]interface{}
	var err error

	switch job.Type {
	case JobTypeRaceData:
		result, err = s.executeRaceDataJob(ctx, job.Parameters)
	case JobTypeDriverData:
		result, err = s.executeDriverDataJob(ctx, job.Parameters)
	case JobTypeConstructor:
		result, err = s.executeConstructorDataJob(ctx, job.Parameters)
	case JobTypeLapTimes:
		result, err = s.executeLapTimesJob(ctx, job.Parameters)
	case JobTypeTelemetry:
		result, err = s.executeTelemetryJob(ctx, job.Parameters)
	case JobTypeHistorical:
		result, err = s.executeHistoricalJob(ctx, job.Parameters)
	case JobTypeSeasonData:
		result, err = s.executeSeasonDataJob(ctx, job.Parameters)
	default:
		err = fmt.Errorf("unknown job type: %s", job.Type)
	}

	// Update job status
	if err != nil {
		s.updateJobStatus(job.ID, JobStatusFailed)
		job.Error = err.Error()
		log.Printf("Job %s failed: %v", job.ID, err)
	} else {
		s.updateJobStatus(job.ID, JobStatusCompleted)
		job.Result = result
		now := time.Now()
		job.CompletedAt = &now
		log.Printf("Job %s completed successfully", job.ID)
	}
}

// executeRaceDataJob executes race data update job
func (s *Scheduler) executeRaceDataJob(ctx context.Context, params map[string]interface{}) (map[string]interface{}, error) {
	year := int(params["year"].(float64))

	// Get current races for the year
	url := fmt.Sprintf("%s/races?year=%d", s.pythonURL, year)

	resp, err := s.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch races: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to fetch races: status %d", resp.StatusCode)
	}

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %v", err)
	}

	return result, nil
}

// executeDriverDataJob executes driver data update job
func (s *Scheduler) executeDriverDataJob(ctx context.Context, params map[string]interface{}) (map[string]interface{}, error) {
	year := int(params["year"].(float64))

	// Get current season drivers
	url := fmt.Sprintf("%s/races?year=%d", s.pythonURL, year)

	resp, err := s.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch drivers: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to fetch drivers: status %d", resp.StatusCode)
	}

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %v", err)
	}

	return result, nil
}

// executeConstructorDataJob executes constructor data update job
func (s *Scheduler) executeConstructorDataJob(ctx context.Context, params map[string]interface{}) (map[string]interface{}, error) {
	year := int(params["year"].(float64))

	// Get current season constructors
	url := fmt.Sprintf("%s/races?year=%d", s.pythonURL, year)

	resp, err := s.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch constructors: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to fetch constructors: status %d", resp.StatusCode)
	}

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %v", err)
	}

	return result, nil
}

// executeLapTimesJob executes lap times update job
func (s *Scheduler) executeLapTimesJob(ctx context.Context, params map[string]interface{}) (map[string]interface{}, error) {
	year := int(params["year"].(float64))
	raceID := int(params["race_id"].(float64))

	// Get lap times for specific race
	url := fmt.Sprintf("%s/race/%d/laptimes?year=%d", s.pythonURL, raceID, year)

	resp, err := s.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch lap times: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to fetch lap times: status %d", resp.StatusCode)
	}

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %v", err)
	}

	return result, nil
}

// executeTelemetryJob executes telemetry update job
func (s *Scheduler) executeTelemetryJob(ctx context.Context, params map[string]interface{}) (map[string]interface{}, error) {
	year := int(params["year"].(float64))
	raceID := int(params["race_id"].(float64))
	driver := params["driver"].(string)
	lap := int(params["lap"].(float64))

	// Get telemetry for specific driver and lap
	url := fmt.Sprintf("%s/race/%d/telemetry?year=%d&driver=%s&lap=%d", s.pythonURL, raceID, year, driver, lap)

	resp, err := s.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch telemetry: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to fetch telemetry: status %d", resp.StatusCode)
	}

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %v", err)
	}

	return result, nil
}

// executeHistoricalJob executes historical data update job
func (s *Scheduler) executeHistoricalJob(ctx context.Context, params map[string]interface{}) (map[string]interface{}, error) {
	startYear := int(params["start_year"].(float64))
	endYear := int(params["end_year"].(float64))

	// Get historical data
	url := fmt.Sprintf("%s/historical?start_year=%d&end_year=%d", s.pythonURL, startYear, endYear)

	resp, err := s.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch historical data: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to fetch historical data: status %d", resp.StatusCode)
	}

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %v", err)
	}

	return result, nil
}

// executeSeasonDataJob executes season data update job
func (s *Scheduler) executeSeasonDataJob(ctx context.Context, params map[string]interface{}) (map[string]interface{}, error) {
	year := int(params["year"].(float64))

	// Process complete season through pipeline
	url := fmt.Sprintf("%s/pipeline/process-season?year=%d", s.pythonURL, year)

	resp, err := s.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to process season: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to process season: status %d", resp.StatusCode)
	}

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %v", err)
	}

	return result, nil
}

// addJob adds a job to the scheduler
func (s *Scheduler) addJob(job *Job) {
	s.jobsMutex.Lock()
	defer s.jobsMutex.Unlock()
	s.jobs[job.ID] = job
}

// AddJob adds a job to the scheduler (public method)
func (s *Scheduler) AddJob(job *Job) {
	s.addJob(job)
}

// updateJobStatus updates the status of a job
func (s *Scheduler) updateJobStatus(jobID string, status JobStatus) {
	s.jobsMutex.Lock()
	defer s.jobsMutex.Unlock()

	if job, exists := s.jobs[jobID]; exists {
		job.Status = status
	}
}

// UpdateJobStatus updates the status of a job (public method)
func (s *Scheduler) UpdateJobStatus(jobID string, status JobStatus) {
	s.updateJobStatus(jobID, status)
}

// GetJob returns a job by ID
func (s *Scheduler) GetJob(jobID string) (*Job, bool) {
	s.jobsMutex.RLock()
	defer s.jobsMutex.RUnlock()

	job, exists := s.jobs[jobID]
	return job, exists
}

// GetJobs returns all jobs
func (s *Scheduler) GetJobs() []*Job {
	s.jobsMutex.RLock()
	defer s.jobsMutex.RUnlock()

	jobs := make([]*Job, 0, len(s.jobs))
	for _, job := range s.jobs {
		jobs = append(jobs, job)
	}

	return jobs
}

// GetJobsByType returns jobs filtered by type
func (s *Scheduler) GetJobsByType(jobType JobType) []*Job {
	s.jobsMutex.RLock()
	defer s.jobsMutex.RUnlock()

	var jobs []*Job
	for _, job := range s.jobs {
		if job.Type == jobType {
			jobs = append(jobs, job)
		}
	}

	return jobs
}

// GetJobsByStatus returns jobs filtered by status
func (s *Scheduler) GetJobsByStatus(status JobStatus) []*Job {
	s.jobsMutex.RLock()
	defer s.jobsMutex.RUnlock()

	var jobs []*Job
	for _, job := range s.jobs {
		if job.Status == status {
			jobs = append(jobs, job)
		}
	}

	return jobs
}

// processJobs processes jobs in the background
func (s *Scheduler) processJobs() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-s.ctx.Done():
			return
		case <-ticker.C:
			s.cleanupOldJobs()
		}
	}
}

// cleanupOldJobs removes old completed jobs
func (s *Scheduler) cleanupOldJobs() {
	s.jobsMutex.Lock()
	defer s.jobsMutex.Unlock()

	cutoff := time.Now().Add(-24 * time.Hour) // Keep jobs for 24 hours

	for jobID, job := range s.jobs {
		if job.Status == JobStatusCompleted && job.CompletedAt != nil && job.CompletedAt.Before(cutoff) {
			delete(s.jobs, jobID)
		}
	}
}
