package handlers

import (
	"net/http"
	"strconv"
	"time"

	"f1-dashboard-backend/internal/services"

	"github.com/gin-gonic/gin"
)

// SchedulerHandler handles scheduler-related HTTP requests
type SchedulerHandler struct {
	scheduler *services.Scheduler
}

// NewSchedulerHandler creates a new scheduler handler
func NewSchedulerHandler(scheduler *services.Scheduler) *SchedulerHandler {
	return &SchedulerHandler{
		scheduler: scheduler,
	}
}

// GetJobs returns all jobs
func (h *SchedulerHandler) GetJobs(c *gin.Context) {
	jobs := h.scheduler.GetJobs()

	c.JSON(http.StatusOK, gin.H{
		"jobs":  jobs,
		"total": len(jobs),
	})
}

// GetJob returns a specific job by ID
func (h *SchedulerHandler) GetJob(c *gin.Context) {
	jobID := c.Param("id")

	job, exists := h.scheduler.GetJob(jobID)
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Job not found",
		})
		return
	}

	c.JSON(http.StatusOK, job)
}

// GetJobsByType returns jobs filtered by type
func (h *SchedulerHandler) GetJobsByType(c *gin.Context) {
	jobType := c.Param("type")

	jobs := h.scheduler.GetJobsByType(services.JobType(jobType))

	c.JSON(http.StatusOK, gin.H{
		"jobs":  jobs,
		"total": len(jobs),
		"type":  jobType,
	})
}

// GetJobsByStatus returns jobs filtered by status
func (h *SchedulerHandler) GetJobsByStatus(c *gin.Context) {
	status := c.Param("status")

	jobs := h.scheduler.GetJobsByStatus(services.JobStatus(status))

	c.JSON(http.StatusOK, gin.H{
		"jobs":   jobs,
		"total":  len(jobs),
		"status": status,
	})
}

// TriggerJobRequest represents a request to trigger a job
type TriggerJobRequest struct {
	Type       string                 `json:"type" binding:"required"`
	Parameters map[string]interface{} `json:"parameters,omitempty"`
}

// TriggerJob triggers a manual job execution
func (h *SchedulerHandler) TriggerJob(c *gin.Context) {
	var req TriggerJobRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request body",
			"details": err.Error(),
		})
		return
	}

	// Create job
	jobID := generateJobID(req.Type)
	job := &services.Job{
		ID:         jobID,
		Type:       services.JobType(req.Type),
		Status:     services.JobStatusPending,
		Parameters: req.Parameters,
		CreatedAt:  time.Now(),
	}

	// Add job to scheduler
	h.scheduler.AddJob(job)

	// Execute job asynchronously
	go h.executeJobAsync(job)

	c.JSON(http.StatusAccepted, gin.H{
		"message": "Job triggered successfully",
		"job_id":  jobID,
		"status":  "pending",
	})
}

// executeJobAsync executes a job asynchronously
func (h *SchedulerHandler) executeJobAsync(job *services.Job) {
	// This would integrate with the actual job execution logic
	// For now, we'll simulate job execution
	time.Sleep(1 * time.Second)

	// Update job status to completed
	h.scheduler.UpdateJobStatus(job.ID, services.JobStatusCompleted)

	// Set completion time
	now := time.Now()
	job.CompletedAt = &now
}

// GetJobStats returns job statistics
func (h *SchedulerHandler) GetJobStats(c *gin.Context) {
	jobs := h.scheduler.GetJobs()

	stats := map[string]int{
		"total":     len(jobs),
		"pending":   0,
		"running":   0,
		"completed": 0,
		"failed":    0,
		"cancelled": 0,
	}

	for _, job := range jobs {
		stats[string(job.Status)]++
	}

	c.JSON(http.StatusOK, gin.H{
		"stats": stats,
	})
}

// GetJobTypes returns available job types
func (h *SchedulerHandler) GetJobTypes(c *gin.Context) {
	jobTypes := []string{
		string(services.JobTypeRaceData),
		string(services.JobTypeDriverData),
		string(services.JobTypeConstructor),
		string(services.JobTypeLapTimes),
		string(services.JobTypeTelemetry),
		string(services.JobTypeHistorical),
		string(services.JobTypeSeasonData),
	}

	c.JSON(http.StatusOK, gin.H{
		"job_types": jobTypes,
	})
}

// TriggerRaceDataJob triggers a race data update job
func (h *SchedulerHandler) TriggerRaceDataJob(c *gin.Context) {
	year := c.DefaultQuery("year", strconv.Itoa(time.Now().Year()))
	raceID := c.Query("race_id")

	parameters := map[string]interface{}{
		"year": year,
	}

	if raceID != "" {
		parameters["race_id"] = raceID
	}

	req := TriggerJobRequest{
		Type:       string(services.JobTypeRaceData),
		Parameters: parameters,
	}

	// Trigger the job
	c.JSON(http.StatusOK, req)
	h.TriggerJob(c)
}

// TriggerDriverDataJob triggers a driver data update job
func (h *SchedulerHandler) TriggerDriverDataJob(c *gin.Context) {
	year := c.DefaultQuery("year", strconv.Itoa(time.Now().Year()))

	parameters := map[string]interface{}{
		"year": year,
	}

	req := TriggerJobRequest{
		Type:       string(services.JobTypeDriverData),
		Parameters: parameters,
	}

	// Trigger the job
	c.JSON(http.StatusOK, req)
	h.TriggerJob(c)
}

// TriggerConstructorDataJob triggers a constructor data update job
func (h *SchedulerHandler) TriggerConstructorDataJob(c *gin.Context) {
	year := c.DefaultQuery("year", strconv.Itoa(time.Now().Year()))

	parameters := map[string]interface{}{
		"year": year,
	}

	req := TriggerJobRequest{
		Type:       string(services.JobTypeConstructor),
		Parameters: parameters,
	}

	// Trigger the job
	c.JSON(http.StatusOK, req)
	h.TriggerJob(c)
}

// TriggerLapTimesJob triggers a lap times update job
func (h *SchedulerHandler) TriggerLapTimesJob(c *gin.Context) {
	year := c.DefaultQuery("year", strconv.Itoa(time.Now().Year()))
	raceID := c.Query("race_id")

	if raceID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "race_id parameter is required",
		})
		return
	}

	parameters := map[string]interface{}{
		"year":    year,
		"race_id": raceID,
	}

	req := TriggerJobRequest{
		Type:       string(services.JobTypeLapTimes),
		Parameters: parameters,
	}

	// Trigger the job
	c.JSON(http.StatusOK, req)
	h.TriggerJob(c)
}

// TriggerTelemetryJob triggers a telemetry update job
func (h *SchedulerHandler) TriggerTelemetryJob(c *gin.Context) {
	year := c.DefaultQuery("year", strconv.Itoa(time.Now().Year()))
	raceID := c.Query("race_id")
	driver := c.DefaultQuery("driver", "VER")
	lap := c.DefaultQuery("lap", "1")

	if raceID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "race_id parameter is required",
		})
		return
	}

	lapNum, err := strconv.Atoi(lap)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid lap number",
		})
		return
	}

	parameters := map[string]interface{}{
		"year":    year,
		"race_id": raceID,
		"driver":  driver,
		"lap":     lapNum,
	}

	req := TriggerJobRequest{
		Type:       string(services.JobTypeTelemetry),
		Parameters: parameters,
	}

	// Trigger the job
	c.JSON(http.StatusOK, req)
	h.TriggerJob(c)
}

// TriggerHistoricalJob triggers a historical data update job
func (h *SchedulerHandler) TriggerHistoricalJob(c *gin.Context) {
	startYear := c.DefaultQuery("start_year", strconv.Itoa(time.Now().Year()-1))
	endYear := c.DefaultQuery("end_year", strconv.Itoa(time.Now().Year()))

	startYearInt, err := strconv.Atoi(startYear)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid start_year",
		})
		return
	}

	endYearInt, err := strconv.Atoi(endYear)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid end_year",
		})
		return
	}

	if startYearInt > endYearInt {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "start_year must be <= end_year",
		})
		return
	}

	parameters := map[string]interface{}{
		"start_year": startYearInt,
		"end_year":   endYearInt,
	}

	req := TriggerJobRequest{
		Type:       string(services.JobTypeHistorical),
		Parameters: parameters,
	}

	// Trigger the job
	c.JSON(http.StatusOK, req)
	h.TriggerJob(c)
}

// TriggerSeasonDataJob triggers a season data processing job
func (h *SchedulerHandler) TriggerSeasonDataJob(c *gin.Context) {
	year := c.DefaultQuery("year", strconv.Itoa(time.Now().Year()))
	includeTelemetry := c.DefaultQuery("include_telemetry", "false")

	parameters := map[string]interface{}{
		"year":              year,
		"include_telemetry": includeTelemetry == "true",
	}

	req := TriggerJobRequest{
		Type:       string(services.JobTypeSeasonData),
		Parameters: parameters,
	}

	// Trigger the job
	c.JSON(http.StatusOK, req)
	h.TriggerJob(c)
}

// generateJobID generates a unique job ID
func generateJobID(jobType string) string {
	return jobType + "_" + strconv.FormatInt(time.Now().UnixNano(), 10)
}
