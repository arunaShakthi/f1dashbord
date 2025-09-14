package services

import (
	"testing"
	"time"
)

func TestScheduler(t *testing.T) {
	// Create a test scheduler
	scheduler := NewScheduler("http://localhost:5000")

	// Test scheduler creation
	if scheduler == nil {
		t.Fatal("Failed to create scheduler")
	}

	// Test job creation
	job := &Job{
		ID:         "test_job_1",
		Type:       JobTypeRaceData,
		Status:     JobStatusPending,
		Parameters: map[string]interface{}{"year": 2024},
		CreatedAt:  time.Now(),
	}

	// Test adding job
	scheduler.AddJob(job)

	// Test getting job
	retrievedJob, exists := scheduler.GetJob("test_job_1")
	if !exists {
		t.Fatal("Job not found after adding")
	}

	if retrievedJob.ID != job.ID {
		t.Fatal("Retrieved job ID doesn't match")
	}

	// Test updating job status
	scheduler.UpdateJobStatus("test_job_1", JobStatusRunning)

	updatedJob, exists := scheduler.GetJob("test_job_1")
	if !exists {
		t.Fatal("Job not found after updating")
	}

	if updatedJob.Status != JobStatusRunning {
		t.Fatal("Job status not updated correctly")
	}

	// Test getting jobs by status
	runningJobs := scheduler.GetJobsByStatus(JobStatusRunning)
	if len(runningJobs) != 1 {
		t.Fatal("Expected 1 running job, got", len(runningJobs))
	}

	// Test getting jobs by type
	raceJobs := scheduler.GetJobsByType(JobTypeRaceData)
	if len(raceJobs) != 1 {
		t.Fatal("Expected 1 race data job, got", len(raceJobs))
	}
}

func TestQueue(t *testing.T) {
	// Create a test processor
	processor := NewPythonServiceProcessor("http://localhost:5000")

	// Create a test queue
	queue := NewQueue(processor, 2)

	// Test queue creation
	if queue == nil {
		t.Fatal("Failed to create queue")
	}

	// Test enqueueing items
	item1 := &QueueItem{
		ID:         "test_item_1",
		Type:       JobTypeRaceData,
		Priority:   5,
		Data:       map[string]interface{}{"year": 2024},
		CreatedAt:  time.Now(),
		MaxRetries: 3,
	}

	item2 := &QueueItem{
		ID:         "test_item_2",
		Type:       JobTypeDriverData,
		Priority:   3,
		Data:       map[string]interface{}{"year": 2024},
		CreatedAt:  time.Now(),
		MaxRetries: 3,
	}

	err := queue.Enqueue(item1)
	if err != nil {
		t.Fatal("Failed to enqueue item1:", err)
	}

	err = queue.Enqueue(item2)
	if err != nil {
		t.Fatal("Failed to enqueue item2:", err)
	}

	// Test getting items
	items := queue.GetItems()
	if len(items) != 2 {
		t.Fatal("Expected 2 items, got", len(items))
	}

	// Test priority ordering (higher priority first)
	if items[0].Priority < items[1].Priority {
		t.Fatal("Items not ordered by priority")
	}

	// Test dequeueing
	dequeuedItem := queue.Dequeue()
	if dequeuedItem == nil {
		t.Fatal("Failed to dequeue item")
	}

	if dequeuedItem.ID != item1.ID {
		t.Fatal("Dequeued wrong item")
	}

	// Test getting queue stats
	stats := queue.GetQueueStats()
	if stats["pending_items"].(int) != 1 {
		t.Fatal("Expected 1 pending item, got", stats["pending_items"])
	}
}

func TestJobTypes(t *testing.T) {
	// Test all job types are defined
	jobTypes := []JobType{
		JobTypeRaceData,
		JobTypeDriverData,
		JobTypeConstructor,
		JobTypeLapTimes,
		JobTypeTelemetry,
		JobTypeHistorical,
		JobTypeSeasonData,
	}

	for _, jobType := range jobTypes {
		if jobType == "" {
			t.Fatal("Empty job type found")
		}
	}
}

func TestJobStatuses(t *testing.T) {
	// Test all job statuses are defined
	statuses := []JobStatus{
		JobStatusPending,
		JobStatusRunning,
		JobStatusCompleted,
		JobStatusFailed,
		JobStatusCancelled,
	}

	for _, status := range statuses {
		if status == "" {
			t.Fatal("Empty job status found")
		}
	}
}

func TestQueueItemCreation(t *testing.T) {
	// Test queue item creation with all fields
	item := &QueueItem{
		ID:         "test_item",
		Type:       JobTypeRaceData,
		Priority:   5,
		Data:       map[string]interface{}{"year": 2024, "race_id": 1},
		CreatedAt:  time.Now(),
		Retries:    0,
		MaxRetries: 3,
	}

	if item.ID == "" {
		t.Fatal("Item ID is empty")
	}

	if item.Type == "" {
		t.Fatal("Item type is empty")
	}

	if item.CreatedAt.IsZero() {
		t.Fatal("Item created time is zero")
	}
}

func TestSchedulerService(t *testing.T) {
	// This would require a more complex setup with actual configuration
	// For now, we'll just test the basic structure

	// Test that we can create a scheduler service (without starting it)
	// This would require proper configuration setup in a real test
	t.Skip("SchedulerService test requires full configuration setup")
}

func BenchmarkSchedulerJobOperations(b *testing.B) {
	scheduler := NewScheduler("http://localhost:5000")

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		job := &Job{
			ID:         "benchmark_job_" + string(rune(i)),
			Type:       JobTypeRaceData,
			Status:     JobStatusPending,
			Parameters: map[string]interface{}{"year": 2024},
			CreatedAt:  time.Now(),
		}

		scheduler.AddJob(job)
		scheduler.UpdateJobStatus(job.ID, JobStatusRunning)
		scheduler.GetJob(job.ID)
	}
}

func BenchmarkQueueOperations(b *testing.B) {
	processor := NewPythonServiceProcessor("http://localhost:5000")
	queue := NewQueue(processor, 2)

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		item := &QueueItem{
			ID:         "benchmark_item_" + string(rune(i)),
			Type:       JobTypeRaceData,
			Priority:   i % 10,
			Data:       map[string]interface{}{"year": 2024},
			CreatedAt:  time.Now(),
			MaxRetries: 3,
		}

		queue.Enqueue(item)
		queue.Dequeue()
	}
}
