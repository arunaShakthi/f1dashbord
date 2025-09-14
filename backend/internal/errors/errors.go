package errors

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// ErrorCode represents a specific error type
type ErrorCode string

const (
	// Database errors
	ErrorCodeDatabaseConnection ErrorCode = "DATABASE_CONNECTION_ERROR"
	ErrorCodeDatabaseQuery      ErrorCode = "DATABASE_QUERY_ERROR"
	ErrorCodeDatabaseMigration  ErrorCode = "DATABASE_MIGRATION_ERROR"
	ErrorCodeDatabaseTimeout    ErrorCode = "DATABASE_TIMEOUT_ERROR"

	// Redis errors
	ErrorCodeRedisConnection ErrorCode = "REDIS_CONNECTION_ERROR"
	ErrorCodeRedisOperation  ErrorCode = "REDIS_OPERATION_ERROR"
	ErrorCodeRedisTimeout    ErrorCode = "REDIS_TIMEOUT_ERROR"

	// API errors
	ErrorCodeInvalidRequest     ErrorCode = "INVALID_REQUEST_ERROR"
	ErrorCodeUnauthorized       ErrorCode = "UNAUTHORIZED_ERROR"
	ErrorCodeForbidden          ErrorCode = "FORBIDDEN_ERROR"
	ErrorCodeNotFound           ErrorCode = "NOT_FOUND_ERROR"
	ErrorCodeMethodNotAllowed   ErrorCode = "METHOD_NOT_ALLOWED_ERROR"
	ErrorCodeTooManyRequests    ErrorCode = "TOO_MANY_REQUESTS_ERROR"
	ErrorCodeInternalServer     ErrorCode = "INTERNAL_SERVER_ERROR"
	ErrorCodeServiceUnavailable ErrorCode = "SERVICE_UNAVAILABLE_ERROR"

	// Scheduler errors
	ErrorCodeSchedulerStart    ErrorCode = "SCHEDULER_START_ERROR"
	ErrorCodeSchedulerStop     ErrorCode = "SCHEDULER_STOP_ERROR"
	ErrorCodeJobExecution      ErrorCode = "JOB_EXECUTION_ERROR"
	ErrorCodeJobTimeout        ErrorCode = "JOB_TIMEOUT_ERROR"
	ErrorCodeJobRetryExhausted ErrorCode = "JOB_RETRY_EXHAUSTED_ERROR"

	// Queue errors
	ErrorCodeQueueFull       ErrorCode = "QUEUE_FULL_ERROR"
	ErrorCodeQueueTimeout    ErrorCode = "QUEUE_TIMEOUT_ERROR"
	ErrorCodeQueueProcessing ErrorCode = "QUEUE_PROCESSING_ERROR"

	// Python service errors
	ErrorCodePythonServiceConnection ErrorCode = "PYTHON_SERVICE_CONNECTION_ERROR"
	ErrorCodePythonServiceTimeout    ErrorCode = "PYTHON_SERVICE_TIMEOUT_ERROR"
	ErrorCodePythonServiceResponse   ErrorCode = "PYTHON_SERVICE_RESPONSE_ERROR"

	// Data validation errors
	ErrorCodeInvalidData        ErrorCode = "INVALID_DATA_ERROR"
	ErrorCodeDataValidation     ErrorCode = "DATA_VALIDATION_ERROR"
	ErrorCodeDataTransformation ErrorCode = "DATA_TRANSFORMATION_ERROR"

	// Configuration errors
	ErrorCodeInvalidConfig    ErrorCode = "INVALID_CONFIG_ERROR"
	ErrorCodeConfigNotFound   ErrorCode = "CONFIG_NOT_FOUND_ERROR"
	ErrorCodeConfigValidation ErrorCode = "CONFIG_VALIDATION_ERROR"
)

// ErrorSeverity represents the severity level of an error
type ErrorSeverity string

const (
	SeverityLow      ErrorSeverity = "low"
	SeverityMedium   ErrorSeverity = "medium"
	SeverityHigh     ErrorSeverity = "high"
	SeverityCritical ErrorSeverity = "critical"
)

// F1Error represents a structured error with additional context
type F1Error struct {
	Code           ErrorCode              `json:"code"`
	Message        string                 `json:"message"`
	Details        string                 `json:"details,omitempty"`
	Severity       ErrorSeverity          `json:"severity"`
	HTTPStatusCode int                    `json:"http_status_code"`
	Timestamp      time.Time              `json:"timestamp"`
	RequestID      string                 `json:"request_id,omitempty"`
	UserID         string                 `json:"user_id,omitempty"`
	Component      string                 `json:"component,omitempty"`
	Operation      string                 `json:"operation,omitempty"`
	Retryable      bool                   `json:"retryable"`
	RetryAfter     *time.Duration         `json:"retry_after,omitempty"`
	Context        map[string]interface{} `json:"context,omitempty"`
	Cause          error                  `json:"-"`
}

// Error implements the error interface
func (e *F1Error) Error() string {
	return fmt.Sprintf("[%s] %s: %s", e.Code, e.Message, e.Details)
}

// Unwrap returns the underlying error
func (e *F1Error) Unwrap() error {
	return e.Cause
}

// NewF1Error creates a new F1Error
func NewF1Error(code ErrorCode, message string, severity ErrorSeverity, httpStatus int) *F1Error {
	return &F1Error{
		Code:           code,
		Message:        message,
		Severity:       severity,
		HTTPStatusCode: httpStatus,
		Timestamp:      time.Now(),
		Retryable:      isRetryable(code),
	}
}

// WithDetails adds details to the error
func (e *F1Error) WithDetails(details string) *F1Error {
	e.Details = details
	return e
}

// WithCause adds the underlying cause to the error
func (e *F1Error) WithCause(cause error) *F1Error {
	e.Cause = cause
	return e
}

// WithRequestID adds request ID to the error
func (e *F1Error) WithRequestID(requestID string) *F1Error {
	e.RequestID = requestID
	return e
}

// WithUserID adds user ID to the error
func (e *F1Error) WithUserID(userID string) *F1Error {
	e.UserID = userID
	return e
}

// WithComponent adds component information to the error
func (e *F1Error) WithComponent(component string) *F1Error {
	e.Component = component
	return e
}

// WithOperation adds operation information to the error
func (e *F1Error) WithOperation(operation string) *F1Error {
	e.Operation = operation
	return e
}

// WithRetryAfter adds retry after duration to the error
func (e *F1Error) WithRetryAfter(duration time.Duration) *F1Error {
	e.RetryAfter = &duration
	return e
}

// WithContext adds additional context to the error
func (e *F1Error) WithContext(key string, value interface{}) *F1Error {
	if e.Context == nil {
		e.Context = make(map[string]interface{})
	}
	e.Context[key] = value
	return e
}

// ToJSON converts the error to JSON
func (e *F1Error) ToJSON() ([]byte, error) {
	return json.Marshal(e)
}

// isRetryable determines if an error is retryable based on its code
func isRetryable(code ErrorCode) bool {
	retryableCodes := map[ErrorCode]bool{
		ErrorCodeDatabaseConnection:      true,
		ErrorCodeDatabaseTimeout:         true,
		ErrorCodeRedisConnection:         true,
		ErrorCodeRedisTimeout:            true,
		ErrorCodeServiceUnavailable:      true,
		ErrorCodeJobTimeout:              true,
		ErrorCodeQueueTimeout:            true,
		ErrorCodePythonServiceConnection: true,
		ErrorCodePythonServiceTimeout:    true,
	}

	return retryableCodes[code]
}

// ErrorHandler handles errors and provides appropriate responses
type ErrorHandler struct {
	logger Logger
}

// Logger interface for error logging
type Logger interface {
	Error(msg string, fields ...interface{})
	Warn(msg string, fields ...interface{})
	Info(msg string, fields ...interface{})
	Debug(msg string, fields ...interface{})
}

// NewErrorHandler creates a new error handler
func NewErrorHandler(logger Logger) *ErrorHandler {
	return &ErrorHandler{
		logger: logger,
	}
}

// HandleError handles an error and logs it appropriately
func (h *ErrorHandler) HandleError(err error, context map[string]interface{}) {
	f1Err, ok := err.(*F1Error)
	if !ok {
		f1Err = NewF1Error(ErrorCodeInternalServer, "Unknown error", SeverityMedium, http.StatusInternalServerError).
			WithCause(err)
	}

	// Add context to error
	for key, value := range context {
		f1Err.WithContext(key, value)
	}

	// Log based on severity
	switch f1Err.Severity {
	case SeverityCritical:
		h.logger.Error("Critical error occurred",
			"code", f1Err.Code,
			"message", f1Err.Message,
			"details", f1Err.Details,
			"component", f1Err.Component,
			"operation", f1Err.Operation,
			"context", f1Err.Context,
			"cause", f1Err.Cause)
	case SeverityHigh:
		h.logger.Error("High severity error occurred",
			"code", f1Err.Code,
			"message", f1Err.Message,
			"details", f1Err.Details,
			"component", f1Err.Component,
			"operation", f1Err.Operation,
			"context", f1Err.Context)
	case SeverityMedium:
		h.logger.Warn("Medium severity error occurred",
			"code", f1Err.Code,
			"message", f1Err.Message,
			"details", f1Err.Details,
			"component", f1Err.Component,
			"operation", f1Err.Operation)
	case SeverityLow:
		h.logger.Info("Low severity error occurred",
			"code", f1Err.Code,
			"message", f1Err.Message,
			"details", f1Err.Details)
	}
}

// Common error constructors
func NewDatabaseError(operation string, cause error) *F1Error {
	return NewF1Error(ErrorCodeDatabaseQuery, "Database operation failed", SeverityHigh, http.StatusInternalServerError).
		WithOperation(operation).
		WithCause(cause).
		WithComponent("database")
}

func NewRedisError(operation string, cause error) *F1Error {
	return NewF1Error(ErrorCodeRedisOperation, "Redis operation failed", SeverityMedium, http.StatusInternalServerError).
		WithOperation(operation).
		WithCause(cause).
		WithComponent("redis")
}

func NewSchedulerError(operation string, cause error) *F1Error {
	return NewF1Error(ErrorCodeJobExecution, "Scheduler operation failed", SeverityHigh, http.StatusInternalServerError).
		WithOperation(operation).
		WithCause(cause).
		WithComponent("scheduler")
}

func NewPythonServiceError(operation string, cause error) *F1Error {
	return NewF1Error(ErrorCodePythonServiceConnection, "Python service operation failed", SeverityHigh, http.StatusServiceUnavailable).
		WithOperation(operation).
		WithCause(cause).
		WithComponent("python_service")
}

func NewValidationError(field string, value interface{}, reason string) *F1Error {
	return NewF1Error(ErrorCodeDataValidation, "Data validation failed", SeverityMedium, http.StatusBadRequest).
		WithDetails(fmt.Sprintf("Field '%s' with value '%v' failed validation: %s", field, value, reason)).
		WithComponent("validation")
}

func NewNotFoundError(resource string, identifier string) *F1Error {
	return NewF1Error(ErrorCodeNotFound, "Resource not found", SeverityLow, http.StatusNotFound).
		WithDetails(fmt.Sprintf("Resource '%s' with identifier '%s' not found", resource, identifier))
}

func NewUnauthorizedError(reason string) *F1Error {
	return NewF1Error(ErrorCodeUnauthorized, "Unauthorized access", SeverityHigh, http.StatusUnauthorized).
		WithDetails(reason)
}

func NewRateLimitError(retryAfter time.Duration) *F1Error {
	return NewF1Error(ErrorCodeTooManyRequests, "Rate limit exceeded", SeverityMedium, http.StatusTooManyRequests).
		WithRetryAfter(retryAfter)
}

func NewTimeoutError(operation string, timeout time.Duration) *F1Error {
	return NewF1Error(ErrorCodeJobTimeout, "Operation timed out", SeverityHigh, http.StatusRequestTimeout).
		WithOperation(operation).
		WithDetails(fmt.Sprintf("Operation '%s' timed out after %v", operation, timeout)).
		WithRetryAfter(timeout)
}
