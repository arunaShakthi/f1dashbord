package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

// CacheStrategy represents different caching strategies
type CacheStrategy string

const (
	StrategyWriteThrough CacheStrategy = "write_through"
	StrategyWriteBehind  CacheStrategy = "write_behind"
	StrategyWriteAround  CacheStrategy = "write_around"
	StrategyRefreshAhead CacheStrategy = "refresh_ahead"
)

// CacheConfig represents configuration for advanced caching
type CacheConfig struct {
	Strategy        CacheStrategy `json:"strategy"`
	TTL             time.Duration `json:"ttl"`
	MaxSize         int           `json:"max_size"`
	RefreshInterval time.Duration `json:"refresh_interval"`
	WriteBufferSize int           `json:"write_buffer_size"`
	ReadBufferSize  int           `json:"read_buffer_size"`
}

// CacheEntry represents a cached entry
type CacheEntry struct {
	Key         string                 `json:"key"`
	Value       interface{}            `json:"value"`
	ExpiresAt   time.Time              `json:"expires_at"`
	CreatedAt   time.Time              `json:"created_at"`
	AccessedAt  time.Time              `json:"accessed_at"`
	AccessCount int64                  `json:"access_count"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
}

// AdvancedCache provides advanced caching capabilities
type AdvancedCache struct {
	redis    *redis.Client
	memory   map[string]*CacheEntry
	memoryMu sync.RWMutex
	config   *CacheConfig
	stats    *CacheStats
	statsMu  sync.RWMutex
}

// CacheStats represents cache statistics
type CacheStats struct {
	Hits       int64     `json:"hits"`
	Misses     int64     `json:"misses"`
	Sets       int64     `json:"sets"`
	Deletes    int64     `json:"deletes"`
	Evictions  int64     `json:"evictions"`
	MemorySize int64     `json:"memory_size"`
	LastReset  time.Time `json:"last_reset"`
}

// NewAdvancedCache creates a new advanced cache
func NewAdvancedCache(redis *redis.Client, config *CacheConfig) *AdvancedCache {
	if config == nil {
		config = &CacheConfig{
			Strategy:        StrategyWriteThrough,
			TTL:             5 * time.Minute,
			MaxSize:         1000,
			RefreshInterval: 1 * time.Minute,
			WriteBufferSize: 100,
			ReadBufferSize:  100,
		}
	}

	return &AdvancedCache{
		redis:  redis,
		memory: make(map[string]*CacheEntry),
		config: config,
		stats: &CacheStats{
			LastReset: time.Now(),
		},
	}
}

// Get retrieves a value from cache
func (ac *AdvancedCache) Get(ctx context.Context, key string) (interface{}, bool) {
	ac.statsMu.Lock()
	defer ac.statsMu.Unlock()

	// Try memory cache first
	ac.memoryMu.RLock()
	if entry, exists := ac.memory[key]; exists {
		if time.Now().Before(entry.ExpiresAt) {
			// Update access info
			entry.AccessedAt = time.Now()
			entry.AccessCount++
			ac.memoryMu.RUnlock()
			ac.stats.Hits++
			return entry.Value, true
		} else {
			// Expired, remove from memory
			delete(ac.memory, entry.Key)
		}
	}
	ac.memoryMu.RUnlock()

	// Try Redis cache
	if ac.redis != nil {
		val, err := ac.redis.Get(ctx, key).Result()
		if err == nil {
			var value interface{}
			if err := json.Unmarshal([]byte(val), &value); err == nil {
				// Store in memory cache
				ac.setMemoryEntry(key, value, ac.config.TTL)
				ac.stats.Hits++
				return value, true
			}
		}
	}

	ac.stats.Misses++
	return nil, false
}

// Set stores a value in cache
func (ac *AdvancedCache) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	ac.statsMu.Lock()
	ac.stats.Sets++
	ac.statsMu.Unlock()

	if ttl == 0 {
		ttl = ac.config.TTL
	}

	// Store in memory cache
	ac.setMemoryEntry(key, value, ttl)

	// Store in Redis based on strategy
	switch ac.config.Strategy {
	case StrategyWriteThrough:
		return ac.writeThrough(ctx, key, value, ttl)
	case StrategyWriteBehind:
		return ac.writeBehind(ctx, key, value, ttl)
	case StrategyWriteAround:
		return ac.writeAround(ctx, key, value, ttl)
	default:
		return ac.writeThrough(ctx, key, value, ttl)
	}
}

// Delete removes a value from cache
func (ac *AdvancedCache) Delete(ctx context.Context, key string) error {
	ac.statsMu.Lock()
	ac.stats.Deletes++
	ac.statsMu.Unlock()

	// Remove from memory
	ac.memoryMu.Lock()
	delete(ac.memory, key)
	ac.memoryMu.Unlock()

	// Remove from Redis
	if ac.redis != nil {
		return ac.redis.Del(ctx, key).Err()
	}

	return nil
}

// Exists checks if a key exists in cache
func (ac *AdvancedCache) Exists(ctx context.Context, key string) bool {
	// Check memory first
	ac.memoryMu.RLock()
	if entry, exists := ac.memory[key]; exists {
		if time.Now().Before(entry.ExpiresAt) {
			ac.memoryMu.RUnlock()
			return true
		}
	}
	ac.memoryMu.RUnlock()

	// Check Redis
	if ac.redis != nil {
		exists, _ := ac.redis.Exists(ctx, key).Result()
		return exists > 0
	}

	return false
}

// Clear clears all cache entries
func (ac *AdvancedCache) Clear(ctx context.Context) error {
	// Clear memory cache
	ac.memoryMu.Lock()
	ac.memory = make(map[string]*CacheEntry)
	ac.memoryMu.Unlock()

	// Clear Redis cache
	if ac.redis != nil {
		return ac.redis.FlushDB(ctx).Err()
	}

	return nil
}

// GetStats returns cache statistics
func (ac *AdvancedCache) GetStats() *CacheStats {
	ac.statsMu.RLock()
	defer ac.statsMu.RUnlock()

	ac.memoryMu.RLock()
	ac.stats.MemorySize = int64(len(ac.memory))
	ac.memoryMu.RUnlock()

	stats := *ac.stats
	return &stats
}

// ResetStats resets cache statistics
func (ac *AdvancedCache) ResetStats() {
	ac.statsMu.Lock()
	defer ac.statsMu.Unlock()

	ac.stats = &CacheStats{
		LastReset: time.Now(),
	}
}

// setMemoryEntry sets an entry in memory cache
func (ac *AdvancedCache) setMemoryEntry(key string, value interface{}, ttl time.Duration) {
	ac.memoryMu.Lock()
	defer ac.memoryMu.Unlock()

	now := time.Now()
	entry := &CacheEntry{
		Key:         key,
		Value:       value,
		ExpiresAt:   now.Add(ttl),
		CreatedAt:   now,
		AccessedAt:  now,
		AccessCount: 1,
	}

	ac.memory[key] = entry

	// Check if we need to evict entries
	if len(ac.memory) > ac.config.MaxSize {
		ac.evictLRU()
	}
}

// evictLRU evicts the least recently used entry
func (ac *AdvancedCache) evictLRU() {
	var oldestKey string
	var oldestTime time.Time

	for key, entry := range ac.memory {
		if oldestKey == "" || entry.AccessedAt.Before(oldestTime) {
			oldestKey = key
			oldestTime = entry.AccessedAt
		}
	}

	if oldestKey != "" {
		delete(ac.memory, oldestKey)
		ac.stats.Evictions++
	}
}

// writeThrough writes to both memory and Redis immediately
func (ac *AdvancedCache) writeThrough(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	if ac.redis == nil {
		return nil
	}

	jsonBytes, err := json.Marshal(value)
	if err != nil {
		return err
	}

	return ac.redis.Set(ctx, key, jsonBytes, ttl).Err()
}

// writeBehind writes to memory immediately and Redis asynchronously
func (ac *AdvancedCache) writeBehind(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	if ac.redis == nil {
		return nil
	}

	// Write to Redis asynchronously
	go func() {
		jsonBytes, err := json.Marshal(value)
		if err != nil {
			return
		}
		ac.redis.Set(context.Background(), key, jsonBytes, ttl)
	}()

	return nil
}

// writeAround writes to Redis but not memory
func (ac *AdvancedCache) writeAround(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	if ac.redis == nil {
		return nil
	}

	jsonBytes, err := json.Marshal(value)
	if err != nil {
		return err
	}

	return ac.redis.Set(ctx, key, jsonBytes, ttl).Err()
}

// CacheManager manages multiple caches
type CacheManager struct {
	caches map[string]*AdvancedCache
	mu     sync.RWMutex
}

// NewCacheManager creates a new cache manager
func NewCacheManager() *CacheManager {
	return &CacheManager{
		caches: make(map[string]*AdvancedCache),
	}
}

// AddCache adds a cache to the manager
func (cm *CacheManager) AddCache(name string, cache *AdvancedCache) {
	cm.mu.Lock()
	defer cm.mu.Unlock()
	cm.caches[name] = cache
}

// GetCache retrieves a cache by name
func (cm *CacheManager) GetCache(name string) (*AdvancedCache, bool) {
	cm.mu.RLock()
	defer cm.mu.RUnlock()
	cache, exists := cm.caches[name]
	return cache, exists
}

// GetAllStats returns statistics for all caches
func (cm *CacheManager) GetAllStats() map[string]*CacheStats {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	stats := make(map[string]*CacheStats)
	for name, cache := range cm.caches {
		stats[name] = cache.GetStats()
	}

	return stats
}

// ClearAll clears all caches
func (cm *CacheManager) ClearAll(ctx context.Context) error {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	for _, cache := range cm.caches {
		if err := cache.Clear(ctx); err != nil {
			return err
		}
	}

	return nil
}

// Predefined cache configurations
var (
	// Database query cache
	DatabaseCacheConfig = &CacheConfig{
		Strategy:        StrategyWriteThrough,
		TTL:             10 * time.Minute,
		MaxSize:         1000,
		RefreshInterval: 5 * time.Minute,
		WriteBufferSize: 50,
		ReadBufferSize:  100,
	}

	// API response cache
	APICacheConfig = &CacheConfig{
		Strategy:        StrategyWriteBehind,
		TTL:             5 * time.Minute,
		MaxSize:         500,
		RefreshInterval: 2 * time.Minute,
		WriteBufferSize: 100,
		ReadBufferSize:  200,
	}

	// Session cache
	SessionCacheConfig = &CacheConfig{
		Strategy:        StrategyWriteThrough,
		TTL:             30 * time.Minute,
		MaxSize:         10000,
		RefreshInterval: 10 * time.Minute,
		WriteBufferSize: 200,
		ReadBufferSize:  500,
	}

	// Scheduler cache
	SchedulerCacheConfig = &CacheConfig{
		Strategy:        StrategyWriteAround,
		TTL:             1 * time.Minute,
		MaxSize:         100,
		RefreshInterval: 30 * time.Second,
		WriteBufferSize: 20,
		ReadBufferSize:  50,
	}
)

// CacheMiddleware creates a caching middleware for HTTP requests
func CacheMiddleware(cache *AdvancedCache, ttl time.Duration) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Only cache GET requests
			if r.Method != "GET" {
				next.ServeHTTP(w, r)
				return
			}

			// Create cache key
			cacheKey := fmt.Sprintf("http:%s:%s", r.Method, r.URL.Path)
			if r.URL.RawQuery != "" {
				cacheKey += "?" + r.URL.RawQuery
			}

			// Try to get from cache
			if cached, exists := cache.Get(r.Context(), cacheKey); exists {
				if response, ok := cached.(map[string]interface{}); ok {
					// Set headers
					if headers, ok := response["headers"].(map[string]string); ok {
						for key, value := range headers {
							w.Header().Set(key, value)
						}
					}

					// Set status code
					if status, ok := response["status"].(int); ok {
						w.WriteHeader(status)
					}

					// Write body
					if body, ok := response["body"].(string); ok {
						w.Write([]byte(body))
					}

					return
				}
			}

			// Cache miss, proceed with request
			next.ServeHTTP(w, r)
		})
	}
}
