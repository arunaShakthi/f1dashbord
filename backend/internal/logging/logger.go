package logging

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"runtime"
	"strings"
	"time"

	"github.com/sirupsen/logrus"
)

// LogLevel represents the logging level
type LogLevel string

const (
	LogLevelDebug LogLevel = "debug"
	LogLevelInfo  LogLevel = "info"
	LogLevelWarn  LogLevel = "warn"
	LogLevelError LogLevel = "error"
	LogLevelFatal LogLevel = "fatal"
)

// LogContext represents additional context for logging
type LogContext struct {
	RequestID string                 `json:"request_id,omitempty"`
	UserID    string                 `json:"user_id,omitempty"`
	Component string                 `json:"component,omitempty"`
	Operation string                 `json:"operation,omitempty"`
	Duration  time.Duration          `json:"duration,omitempty"`
	Status    string                 `json:"status,omitempty"`
	ErrorCode string                 `json:"error_code,omitempty"`
	Fields    map[string]interface{} `json:"fields,omitempty"`
}

// F1Logger is a structured logger for the F1 Dashboard
type F1Logger struct {
	logger *logrus.Logger
	level  LogLevel
}

// NewF1Logger creates a new F1 logger
func NewF1Logger(level LogLevel, output io.Writer) *F1Logger {
	logger := logrus.New()

	// Set output
	if output == nil {
		output = os.Stdout
	}
	logger.SetOutput(output)

	// Set formatter
	logger.SetFormatter(&F1Formatter{})

	// Set level
	switch level {
	case LogLevelDebug:
		logger.SetLevel(logrus.DebugLevel)
	case LogLevelInfo:
		logger.SetLevel(logrus.InfoLevel)
	case LogLevelWarn:
		logger.SetLevel(logrus.WarnLevel)
	case LogLevelError:
		logger.SetLevel(logrus.ErrorLevel)
	case LogLevelFatal:
		logger.SetLevel(logrus.FatalLevel)
	default:
		logger.SetLevel(logrus.InfoLevel)
	}

	return &F1Logger{
		logger: logger,
		level:  level,
	}
}

// F1Formatter is a custom formatter for F1 Dashboard logs
type F1Formatter struct{}

// Format formats the log entry
func (f *F1Formatter) Format(entry *logrus.Entry) ([]byte, error) {
	timestamp := entry.Time.Format(time.RFC3339)
	level := strings.ToUpper(entry.Level.String())

	// Create structured log entry
	logEntry := map[string]interface{}{
		"timestamp": timestamp,
		"level":     level,
		"message":   entry.Message,
	}

	// Add fields
	for key, value := range entry.Data {
		logEntry[key] = value
	}

	// Add caller information
	if entry.HasCaller() {
		logEntry["file"] = entry.Caller.File
		logEntry["line"] = entry.Caller.Line
		logEntry["function"] = entry.Caller.Function
	}

	// Convert to JSON
	jsonBytes, err := json.Marshal(logEntry)
	if err != nil {
		return []byte(fmt.Sprintf("{\"timestamp\":\"%s\",\"level\":\"%s\",\"message\":\"%s\",\"error\":\"%s\"}\n",
			timestamp, level, entry.Message, err.Error())), nil
	}

	return append(jsonBytes, '\n'), nil
}

// Debug logs a debug message
func (l *F1Logger) Debug(msg string, context *LogContext) {
	l.logWithContext(logrus.DebugLevel, msg, context)
}

// Info logs an info message
func (l *F1Logger) Info(msg string, context *LogContext) {
	l.logWithContext(logrus.InfoLevel, msg, context)
}

// Warn logs a warning message
func (l *F1Logger) Warn(msg string, context *LogContext) {
	l.logWithContext(logrus.WarnLevel, msg, context)
}

// Error logs an error message
func (l *F1Logger) Error(msg string, context *LogContext) {
	l.logWithContext(logrus.ErrorLevel, msg, context)
}

// Fatal logs a fatal message and exits
func (l *F1Logger) Fatal(msg string, context *LogContext) {
	l.logWithContext(logrus.FatalLevel, msg, context)
}

// logWithContext logs a message with context
func (l *F1Logger) logWithContext(level logrus.Level, msg string, context *LogContext) {
	entry := l.logger.WithFields(logrus.Fields{})

	if context != nil {
		if context.RequestID != "" {
			entry = entry.WithField("request_id", context.RequestID)
		}
		if context.UserID != "" {
			entry = entry.WithField("user_id", context.UserID)
		}
		if context.Component != "" {
			entry = entry.WithField("component", context.Component)
		}
		if context.Operation != "" {
			entry = entry.WithField("operation", context.Operation)
		}
		if context.Duration > 0 {
			entry = entry.WithField("duration", context.Duration.String())
		}
		if context.Status != "" {
			entry = entry.WithField("status", context.Status)
		}
		if context.ErrorCode != "" {
			entry = entry.WithField("error_code", context.ErrorCode)
		}
		if context.Fields != nil {
			for key, value := range context.Fields {
				entry = entry.WithField(key, value)
			}
		}
	}

	// Add caller information
	_, file, line, ok := runtime.Caller(2)
	if ok {
		entry = entry.WithField("caller", fmt.Sprintf("%s:%d", file, line))
	}

	entry.Log(level, msg)
}

// WithContext creates a new logger with default context
func (l *F1Logger) WithContext(context *LogContext) *F1Logger {
	return &F1Logger{
		logger: l.logger,
		level:  l.level,
	}
}

// GetLevel returns the current log level
func (l *F1Logger) GetLevel() LogLevel {
	return l.level
}

// SetLevel sets the log level
func (l *F1Logger) SetLevel(level LogLevel) {
	l.level = level
	switch level {
	case LogLevelDebug:
		l.logger.SetLevel(logrus.DebugLevel)
	case LogLevelInfo:
		l.logger.SetLevel(logrus.InfoLevel)
	case LogLevelWarn:
		l.logger.SetLevel(logrus.WarnLevel)
	case LogLevelError:
		l.logger.SetLevel(logrus.ErrorLevel)
	case LogLevelFatal:
		l.logger.SetLevel(logrus.FatalLevel)
	}
}

// LoggerManager manages multiple loggers
type LoggerManager struct {
	loggers       map[string]*F1Logger
	defaultLogger *F1Logger
}

// NewLoggerManager creates a new logger manager
func NewLoggerManager() *LoggerManager {
	defaultLogger := NewF1Logger(LogLevelInfo, nil)

	return &LoggerManager{
		loggers: map[string]*F1Logger{
			"default": defaultLogger,
		},
		defaultLogger: defaultLogger,
	}
}

// GetLogger returns a logger by name
func (lm *LoggerManager) GetLogger(name string) *F1Logger {
	if logger, exists := lm.loggers[name]; exists {
		return logger
	}
	return lm.defaultLogger
}

// AddLogger adds a new logger
func (lm *LoggerManager) AddLogger(name string, logger *F1Logger) {
	lm.loggers[name] = logger
}

// GetDefaultLogger returns the default logger
func (lm *LoggerManager) GetDefaultLogger() *F1Logger {
	return lm.defaultLogger
}

// SetDefaultLogger sets the default logger
func (lm *LoggerManager) SetDefaultLogger(logger *F1Logger) {
	lm.defaultLogger = logger
	lm.loggers["default"] = logger
}

// LoggingMiddleware creates a logging middleware for HTTP requests
func LoggingMiddleware(logger *F1Logger) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			// Create context
			context := &LogContext{
				RequestID: r.Header.Get("X-Request-ID"),
				Component: "http",
				Operation: r.Method + " " + r.URL.Path,
			}

			// Log request
			logger.Info("HTTP request started", context)

			// Wrap response writer to capture status code
			wrapped := &responseWriter{ResponseWriter: w, statusCode: 200}

			// Call next handler
			next.ServeHTTP(wrapped, r)

			// Calculate duration
			duration := time.Since(start)
			context.Duration = duration
			context.Status = fmt.Sprintf("%d", wrapped.statusCode)

			// Log response
			if wrapped.statusCode >= 400 {
				logger.Error("HTTP request completed with error", context)
			} else {
				logger.Info("HTTP request completed", context)
			}
		})
	}
}

// responseWriter wraps http.ResponseWriter to capture status code
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

// Predefined loggers
var (
	// Component loggers
	DatabaseLogger   = "database"
	RedisLogger      = "redis"
	SchedulerLogger  = "scheduler"
	QueueLogger      = "queue"
	PythonLogger     = "python_service"
	HTTPLogger       = "http"
	ValidationLogger = "validation"
	CacheLogger      = "cache"
	MetricsLogger    = "metrics"
)

// Common logging functions
func LogDatabaseOperation(logger *F1Logger, operation string, duration time.Duration, err error) {
	context := &LogContext{
		Component: DatabaseLogger,
		Operation: operation,
		Duration:  duration,
	}

	if err != nil {
		context.ErrorCode = "DATABASE_ERROR"
		context.Fields = map[string]interface{}{
			"error": err.Error(),
		}
		logger.Error("Database operation failed", context)
	} else {
		logger.Info("Database operation completed", context)
	}
}

func LogRedisOperation(logger *F1Logger, operation string, duration time.Duration, err error) {
	context := &LogContext{
		Component: RedisLogger,
		Operation: operation,
		Duration:  duration,
	}

	if err != nil {
		context.ErrorCode = "REDIS_ERROR"
		context.Fields = map[string]interface{}{
			"error": err.Error(),
		}
		logger.Error("Redis operation failed", context)
	} else {
		logger.Info("Redis operation completed", context)
	}
}

func LogSchedulerJob(logger *F1Logger, jobType, jobID, status string, duration time.Duration, err error) {
	context := &LogContext{
		Component: SchedulerLogger,
		Operation: "job_execution",
		Duration:  duration,
		Fields: map[string]interface{}{
			"job_type": jobType,
			"job_id":   jobID,
		},
	}

	if err != nil {
		context.ErrorCode = "SCHEDULER_ERROR"
		context.Fields["error"] = err.Error()
		logger.Error("Scheduler job failed", context)
	} else {
		context.Status = status
		logger.Info("Scheduler job completed", context)
	}
}

func LogQueueOperation(logger *F1Logger, operation, itemType, itemID, status string, duration time.Duration, err error) {
	context := &LogContext{
		Component: QueueLogger,
		Operation: operation,
		Duration:  duration,
		Fields: map[string]interface{}{
			"item_type": itemType,
			"item_id":   itemID,
		},
	}

	if err != nil {
		context.ErrorCode = "QUEUE_ERROR"
		context.Fields["error"] = err.Error()
		logger.Error("Queue operation failed", context)
	} else {
		context.Status = status
		logger.Info("Queue operation completed", context)
	}
}

func LogPythonServiceRequest(logger *F1Logger, endpoint, method string, duration time.Duration, statusCode int, err error) {
	context := &LogContext{
		Component: PythonLogger,
		Operation: method + " " + endpoint,
		Duration:  duration,
		Status:    fmt.Sprintf("%d", statusCode),
		Fields: map[string]interface{}{
			"endpoint": endpoint,
			"method":   method,
		},
	}

	if err != nil {
		context.ErrorCode = "PYTHON_SERVICE_ERROR"
		context.Fields["error"] = err.Error()
		logger.Error("Python service request failed", context)
	} else if statusCode >= 400 {
		context.ErrorCode = "PYTHON_SERVICE_ERROR"
		logger.Error("Python service request failed", context)
	} else {
		logger.Info("Python service request completed", context)
	}
}
