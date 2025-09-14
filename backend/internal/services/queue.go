package services

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

// QueueItem represents an item in the queue
type QueueItem struct {
	ID         string                 `json:"id"`
	Type       JobType                `json:"type"`
	Priority   int                    `json:"priority"` // Higher number = higher priority
	Data       map[string]interface{} `json:"data"`
	CreatedAt  time.Time              `json:"created_at"`
	Retries    int                    `json:"retries"`
	MaxRetries int                    `json:"max_retries"`
}

// QueueStatus represents the status of a queue item
type QueueStatus string

const (
	QueueStatusPending    QueueStatus = "pending"
	QueueStatusProcessing QueueStatus = "processing"
	QueueStatusCompleted  QueueStatus = "completed"
	QueueStatusFailed     QueueStatus = "failed"
	QueueStatusRetrying   QueueStatus = "retrying"
)

// QueueResult represents the result of processing a queue item
type QueueResult struct {
	ItemID      string                 `json:"item_id"`
	Status      QueueStatus            `json:"status"`
	Result      map[string]interface{} `json:"result,omitempty"`
	Error       string                 `json:"error,omitempty"`
	ProcessedAt time.Time              `json:"processed_at"`
}

// QueueProcessor defines the interface for processing queue items
type QueueProcessor interface {
	Process(ctx context.Context, item *QueueItem) (*QueueResult, error)
}

// Queue manages a priority queue of jobs
type Queue struct {
	items        []*QueueItem
	itemsMutex   sync.RWMutex
	processor    QueueProcessor
	results      map[string]*QueueResult
	resultsMutex sync.RWMutex
	ctx          context.Context
	cancel       context.CancelFunc
	workers      int
	workerPool   chan struct{}
}

// NewQueue creates a new queue instance
func NewQueue(processor QueueProcessor, workers int) *Queue {
	ctx, cancel := context.WithCancel(context.Background())

	return &Queue{
		items:      make([]*QueueItem, 0),
		processor:  processor,
		results:    make(map[string]*QueueResult),
		ctx:        ctx,
		cancel:     cancel,
		workers:    workers,
		workerPool: make(chan struct{}, workers),
	}
}

// Start starts the queue processing
func (q *Queue) Start() {
	log.Printf("Starting queue with %d workers", q.workers)

	// Start worker goroutines
	for i := 0; i < q.workers; i++ {
		go q.worker()
	}

	// Start cleanup goroutine
	go q.cleanup()
}

// Stop stops the queue processing
func (q *Queue) Stop() {
	log.Println("Stopping queue...")
	q.cancel()
	log.Println("Queue stopped")
}

// Enqueue adds an item to the queue
func (q *Queue) Enqueue(item *QueueItem) error {
	if item.ID == "" {
		item.ID = generateQueueItemID()
	}

	if item.CreatedAt.IsZero() {
		item.CreatedAt = time.Now()
	}

	if item.MaxRetries == 0 {
		item.MaxRetries = 3
	}

	q.itemsMutex.Lock()
	defer q.itemsMutex.Unlock()

	// Insert item in priority order (higher priority first)
	inserted := false
	for i, existingItem := range q.items {
		if item.Priority > existingItem.Priority {
			q.items = append(q.items[:i], append([]*QueueItem{item}, q.items[i:]...)...)
			inserted = true
			break
		}
	}

	if !inserted {
		q.items = append(q.items, item)
	}

	log.Printf("Enqueued item %s with priority %d", item.ID, item.Priority)
	return nil
}

// Dequeue removes and returns the highest priority item
func (q *Queue) Dequeue() *QueueItem {
	q.itemsMutex.Lock()
	defer q.itemsMutex.Unlock()

	if len(q.items) == 0 {
		return nil
	}

	item := q.items[0]
	q.items = q.items[1:]

	return item
}

// GetItem returns an item by ID
func (q *Queue) GetItem(itemID string) *QueueItem {
	q.itemsMutex.RLock()
	defer q.itemsMutex.RUnlock()

	for _, item := range q.items {
		if item.ID == itemID {
			return item
		}
	}

	return nil
}

// GetItems returns all items in the queue
func (q *Queue) GetItems() []*QueueItem {
	q.itemsMutex.RLock()
	defer q.itemsMutex.RUnlock()

	items := make([]*QueueItem, len(q.items))
	copy(items, q.items)

	return items
}

// GetResult returns the result of a processed item
func (q *Queue) GetResult(itemID string) (*QueueResult, bool) {
	q.resultsMutex.RLock()
	defer q.resultsMutex.RUnlock()

	result, exists := q.results[itemID]
	return result, exists
}

// GetResults returns all results
func (q *Queue) GetResults() map[string]*QueueResult {
	q.resultsMutex.RLock()
	defer q.resultsMutex.RUnlock()

	results := make(map[string]*QueueResult)
	for k, v := range q.results {
		results[k] = v
	}

	return results
}

// GetQueueStats returns queue statistics
func (q *Queue) GetQueueStats() map[string]interface{} {
	q.itemsMutex.RLock()
	q.resultsMutex.RLock()
	defer q.itemsMutex.RUnlock()
	defer q.resultsMutex.RUnlock()

	statusCounts := make(map[QueueStatus]int)
	for _, result := range q.results {
		statusCounts[result.Status]++
	}

	return map[string]interface{}{
		"pending_items":   len(q.items),
		"total_processed": len(q.results),
		"status_counts":   statusCounts,
		"workers":         q.workers,
		"active_workers":  len(q.workerPool),
	}
}

// worker processes items from the queue
func (q *Queue) worker() {
	for {
		select {
		case <-q.ctx.Done():
			return
		default:
			// Acquire worker slot
			q.workerPool <- struct{}{}

			// Get next item
			item := q.Dequeue()
			if item == nil {
				// No items available, release worker slot and wait
				<-q.workerPool
				time.Sleep(100 * time.Millisecond)
				continue
			}

			// Process item
			q.processItem(item)

			// Release worker slot
			<-q.workerPool
		}
	}
}

// processItem processes a single queue item
func (q *Queue) processItem(item *QueueItem) {
	log.Printf("Processing queue item %s", item.ID)

	ctx, cancel := context.WithTimeout(q.ctx, 5*time.Minute)
	defer cancel()

	// Process the item
	result, err := q.processor.Process(ctx, item)
	if err != nil {
		log.Printf("Failed to process item %s: %v", item.ID, err)

		// Check if we should retry
		if item.Retries < item.MaxRetries {
			item.Retries++
			log.Printf("Retrying item %s (attempt %d/%d)", item.ID, item.Retries, item.MaxRetries)

			// Re-enqueue with lower priority
			item.Priority = item.Priority - 1
			q.Enqueue(item)

			// Store retry result
			q.storeResult(&QueueResult{
				ItemID:      item.ID,
				Status:      QueueStatusRetrying,
				Error:       err.Error(),
				ProcessedAt: time.Now(),
			})
		} else {
			// Max retries exceeded, mark as failed
			q.storeResult(&QueueResult{
				ItemID:      item.ID,
				Status:      QueueStatusFailed,
				Error:       err.Error(),
				ProcessedAt: time.Now(),
			})
		}
	} else {
		// Success
		log.Printf("Successfully processed item %s", item.ID)
		q.storeResult(result)
	}
}

// storeResult stores the result of processing an item
func (q *Queue) storeResult(result *QueueResult) {
	q.resultsMutex.Lock()
	defer q.resultsMutex.Unlock()

	q.results[result.ItemID] = result
}

// cleanup removes old results periodically
func (q *Queue) cleanup() {
	ticker := time.NewTicker(1 * time.Hour)
	defer ticker.Stop()

	for {
		select {
		case <-q.ctx.Done():
			return
		case <-ticker.C:
			q.cleanupOldResults()
		}
	}
}

// cleanupOldResults removes results older than 24 hours
func (q *Queue) cleanupOldResults() {
	q.resultsMutex.Lock()
	defer q.resultsMutex.Unlock()

	cutoff := time.Now().Add(-24 * time.Hour)

	for itemID, result := range q.results {
		if result.ProcessedAt.Before(cutoff) {
			delete(q.results, itemID)
		}
	}
}

// generateQueueItemID generates a unique ID for a queue item
func generateQueueItemID() string {
	return fmt.Sprintf("queue_%d", time.Now().UnixNano())
}

// PythonServiceProcessor implements QueueProcessor for Python service calls
type PythonServiceProcessor struct {
	pythonURL  string
	httpClient *http.Client
}

// NewPythonServiceProcessor creates a new Python service processor
func NewPythonServiceProcessor(pythonURL string) *PythonServiceProcessor {
	return &PythonServiceProcessor{
		pythonURL:  pythonURL,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
}

// Process processes a queue item by calling the Python service
func (p *PythonServiceProcessor) Process(ctx context.Context, item *QueueItem) (*QueueResult, error) {
	// Build URL based on job type
	url := p.buildURL(item.Type, item.Data)

	// Make HTTP request
	resp, err := p.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to call Python service: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("Python service returned status %d", resp.StatusCode)
	}

	// Parse response
	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %v", err)
	}

	return &QueueResult{
		ItemID:      item.ID,
		Status:      QueueStatusCompleted,
		Result:      result,
		ProcessedAt: time.Now(),
	}, nil
}

// buildURL builds the URL for the Python service based on job type
func (p *PythonServiceProcessor) buildURL(jobType JobType, data map[string]interface{}) string {
	baseURL := p.pythonURL

	switch jobType {
	case JobTypeRaceData:
		year := data["year"]
		return fmt.Sprintf("%s/races?year=%v", baseURL, year)

	case JobTypeDriverData:
		year := data["year"]
		raceID := data["race_id"]
		if raceID != nil {
			return fmt.Sprintf("%s/race/%v/drivers?year=%v", baseURL, raceID, year)
		}
		return fmt.Sprintf("%s/races?year=%v", baseURL, year)

	case JobTypeConstructor:
		year := data["year"]
		raceID := data["race_id"]
		if raceID != nil {
			return fmt.Sprintf("%s/race/%v/constructors?year=%v", baseURL, raceID, year)
		}
		return fmt.Sprintf("%s/races?year=%v", baseURL, year)

	case JobTypeLapTimes:
		year := data["year"]
		raceID := data["race_id"]
		return fmt.Sprintf("%s/race/%v/laptimes?year=%v", baseURL, raceID, year)

	case JobTypeTelemetry:
		year := data["year"]
		raceID := data["race_id"]
		driver := data["driver"]
		lap := data["lap"]
		return fmt.Sprintf("%s/race/%v/telemetry?year=%v&driver=%v&lap=%v", baseURL, raceID, year, driver, lap)

	case JobTypeHistorical:
		startYear := data["start_year"]
		endYear := data["end_year"]
		return fmt.Sprintf("%s/historical?start_year=%v&end_year=%v", baseURL, startYear, endYear)

	case JobTypeSeasonData:
		year := data["year"]
		includeTelemetry := data["include_telemetry"]
		return fmt.Sprintf("%s/pipeline/process-season?year=%v&include_telemetry=%v", baseURL, year, includeTelemetry)

	default:
		return baseURL
	}
}
