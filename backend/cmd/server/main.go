package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"
	"time"

	"f1-dashboard-backend/internal/alerting"
	advancedcache "f1-dashboard-backend/internal/cache"
	"f1-dashboard-backend/internal/config"
	"f1-dashboard-backend/internal/errors"
	"f1-dashboard-backend/internal/handlers"
	"f1-dashboard-backend/internal/health"
	"f1-dashboard-backend/internal/logging"
	"f1-dashboard-backend/internal/middleware"
	"f1-dashboard-backend/internal/monitoring"
	"f1-dashboard-backend/internal/services"
	"f1-dashboard-backend/pkg/cache"
	"f1-dashboard-backend/pkg/database"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	// Initialize database (optional for testing)
	var db *sql.DB
	var err error
	if db, err = database.InitDB(); err != nil {
		log.Printf("Failed to initialize database: %v", err)
		log.Println("Continuing without database...")
		db = nil
	} else {
		defer db.Close()

		// Run database migrations
		if err := database.RunMigrations(db); err != nil {
			log.Printf("Failed to run database migrations: %v", err)
			log.Println("Continuing without migrations...")
		} else {
			log.Println("Database migrations completed successfully")
		}
	}

	// Initialize Redis cache (optional for testing)
	var redisClient *redis.Client
	if redisClient, err = cache.InitRedis(); err != nil {
		log.Printf("Failed to initialize Redis: %v", err)
		log.Println("Continuing without Redis...")
		redisClient = nil
	}

	// Initialize Gin router
	r := gin.Default()

	// Add middleware
	r.Use(middleware.CORS())
	r.Use(middleware.Logger())
	r.Use(middleware.Recovery())

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":             "ok",
			"service":            "f1-dashboard-backend",
			"database_connected": db != nil,
			"redis_connected":    redisClient != nil,
		})
	})

	// Initialize logging system
	logger := logging.NewF1Logger(logging.LogLevelInfo, nil)
	errorHandler := errors.NewErrorHandler(logger)

	// Initialize monitoring components
	metricsManager := monitoring.NewMetricsManager()
	healthChecker := health.NewHealthChecker(5 * time.Second)
	alertManager := alerting.NewAlertManager()

	// Add health checks
	if db != nil {
		healthChecker.AddCheck("database", health.NewDatabaseHealthCheck(db))
	}
	if redisClient != nil {
		healthChecker.AddCheck("redis", health.NewRedisHealthCheck(redisClient))
	}
	healthChecker.AddCheck("system", health.NewSystemHealthCheck())

	// Add alert notifiers
	alertManager.AddNotifier(alerting.NewConsoleNotifier())

	// Add alert rules
	alertManager.AddRule(alerting.DatabaseConnectionRule)
	alertManager.AddRule(alerting.RedisConnectionRule)
	alertManager.AddRule(alerting.SchedulerJobFailedRule)
	alertManager.AddRule(alerting.PythonServiceRule)
	alertManager.AddRule(alerting.HighMemoryUsageRule)
	alertManager.AddRule(alerting.HighCPUUsageRule)

	// Initialize advanced caching
	var cacheManager *advancedcache.CacheManager
	if redisClient != nil {
		cacheManager = advancedcache.NewCacheManager()

		// Add different cache types
		databaseCache := advancedcache.NewAdvancedCache(redisClient, advancedcache.DatabaseCacheConfig)
		apiCache := advancedcache.NewAdvancedCache(redisClient, advancedcache.APICacheConfig)
		sessionCache := advancedcache.NewAdvancedCache(redisClient, advancedcache.SessionCacheConfig)
		schedulerCache := advancedcache.NewAdvancedCache(redisClient, advancedcache.SchedulerCacheConfig)

		cacheManager.AddCache("database", databaseCache)
		cacheManager.AddCache("api", apiCache)
		cacheManager.AddCache("session", sessionCache)
		cacheManager.AddCache("scheduler", schedulerCache)
	}

	// Initialize scheduler service
	var schedulerService *services.SchedulerService
	if pythonURL := os.Getenv("PYTHON_SERVICE_URL"); pythonURL != "" {
		// Load scheduler configuration
		schedulerConfig, err := config.LoadSchedulerConfig("config/scheduler.json")
		if err != nil {
			log.Printf("Failed to load scheduler config: %v", err)
			schedulerConfig = config.DefaultSchedulerConfig()
		}

		// Override Python service URL from environment
		schedulerConfig.PythonServiceURL = pythonURL

		// Create scheduler service
		schedulerService = services.NewSchedulerService(schedulerConfig)

		// Start scheduler service
		if err := schedulerService.Start(); err != nil {
			log.Printf("Failed to start scheduler service: %v", err)
			schedulerService = nil
		} else {
			log.Println("Scheduler service started successfully")
		}
	} else {
		log.Println("PYTHON_SERVICE_URL not set, skipping scheduler service")
	}

	// Initialize handlers (pass nil for database and Redis if not available)
	var raceHandler *handlers.RaceHandler
	var driverHandler *handlers.DriverHandler
	var constructorHandler *handlers.ConstructorHandler
	var schedulerHandler *handlers.SchedulerHandler
	var monitoringHandler *handlers.MonitoringHandler

	if db != nil && redisClient != nil {
		raceHandler = handlers.NewRaceHandler(db, redisClient)
		driverHandler = handlers.NewDriverHandler(db, redisClient)
		constructorHandler = handlers.NewConstructorHandler(db, redisClient)
	} else {
		// Create handlers with nil database and Redis for testing
		raceHandler = handlers.NewRaceHandler(nil, nil)
		driverHandler = handlers.NewDriverHandler(nil, nil)
		constructorHandler = handlers.NewConstructorHandler(nil, nil)
	}

	// Initialize scheduler handler if scheduler service is available
	if schedulerService != nil {
		schedulerHandler = handlers.NewSchedulerHandler(schedulerService.GetScheduler())
	}

	// Initialize monitoring handler
	monitoringHandler = handlers.NewMonitoringHandler(metricsManager, healthChecker, alertManager, logger)

	// API routes
	api := r.Group("/api/v1")
	{
		// Race endpoints
		api.GET("/races", raceHandler.GetRaces)
		api.GET("/races/:id/overview", raceHandler.GetRaceOverview)
		api.GET("/races/:id/drivers", driverHandler.GetDrivers)
		api.GET("/races/:id/constructors", constructorHandler.GetConstructors)
		api.GET("/races/:id/laptimes", raceHandler.GetLapTimes)
		api.GET("/races/:id/telemetry", raceHandler.GetTelemetry)

		// Scheduler endpoints (if scheduler service is available)
		if schedulerHandler != nil {
			scheduler := api.Group("/scheduler")
			{
				// Job management
				scheduler.GET("/jobs", schedulerHandler.GetJobs)
				scheduler.GET("/jobs/:id", schedulerHandler.GetJob)
				scheduler.GET("/jobs/type/:type", schedulerHandler.GetJobsByType)
				scheduler.GET("/jobs/status/:status", schedulerHandler.GetJobsByStatus)
				scheduler.POST("/jobs/trigger", schedulerHandler.TriggerJob)
				scheduler.GET("/jobs/stats", schedulerHandler.GetJobStats)
				scheduler.GET("/job-types", schedulerHandler.GetJobTypes)

				// Specific job triggers
				scheduler.POST("/trigger/race-data", schedulerHandler.TriggerRaceDataJob)
				scheduler.POST("/trigger/driver-data", schedulerHandler.TriggerDriverDataJob)
				scheduler.POST("/trigger/constructor-data", schedulerHandler.TriggerConstructorDataJob)
				scheduler.POST("/trigger/lap-times", schedulerHandler.TriggerLapTimesJob)
				scheduler.POST("/trigger/telemetry", schedulerHandler.TriggerTelemetryJob)
				scheduler.POST("/trigger/historical", schedulerHandler.TriggerHistoricalJob)
				scheduler.POST("/trigger/season-data", schedulerHandler.TriggerSeasonDataJob)
			}
		}

		// Monitoring endpoints
		monitoring := api.Group("/monitoring")
		{
			// Metrics endpoints
			monitoring.GET("/metrics", monitoringHandler.GetMetrics)
			monitoring.GET("/metrics/type/:type", monitoringHandler.GetMetricsByType)
			monitoring.GET("/metrics/name/:name", monitoringHandler.GetMetricsByName)
			monitoring.GET("/metrics/summary", monitoringHandler.GetMetricsSummary)
			monitoring.GET("/metrics/system", monitoringHandler.GetSystemMetrics)
			monitoring.GET("/metrics/performance", monitoringHandler.GetPerformanceMetrics)
			monitoring.GET("/metrics/errors", monitoringHandler.GetErrorMetrics)
			monitoring.GET("/metrics/resources", monitoringHandler.GetResourceMetrics)
			monitoring.GET("/metrics/export", monitoringHandler.ExportMetrics)

			// Health check endpoints
			monitoring.GET("/health", monitoringHandler.GetHealthCheck)
			monitoring.GET("/health/ready", monitoringHandler.GetReadinessCheck)
			monitoring.GET("/health/live", monitoringHandler.GetLivenessCheck)

			// Alert endpoints
			monitoring.GET("/alerts", monitoringHandler.GetAlerts)
			monitoring.GET("/alerts/active", monitoringHandler.GetActiveAlerts)
			monitoring.GET("/alerts/level/:level", monitoringHandler.GetAlertsByLevel)
			monitoring.GET("/alerts/component/:component", monitoringHandler.GetAlertsByComponent)
			monitoring.GET("/alerts/summary", monitoringHandler.GetAlertSummary)
			monitoring.POST("/alerts/:id/resolve", monitoringHandler.ResolveAlert)

			// Dashboard and logs
			monitoring.GET("/dashboard", monitoringHandler.GetDashboard)
			monitoring.GET("/logs", monitoringHandler.GetLogs)
			monitoring.GET("/config", monitoringHandler.GetMonitoringConfig)
		}
	}

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	log.Printf("API available at http://localhost:%s/api/v1", port)

	// Graceful shutdown
	defer func() {
		if schedulerService != nil {
			schedulerService.Stop()
		}
		if alertManager != nil {
			alertManager.Stop()
		}
		if metricsManager != nil {
			metricsManager.Stop()
		}
		if cacheManager != nil {
			cacheManager.ClearAll(context.Background())
		}
	}()

	if err := r.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
