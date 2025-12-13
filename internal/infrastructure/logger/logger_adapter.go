package logger

import (
	"sso/internal/shared/logger"
	"sso/internal/usecase/ports"
)

// LoggerAdapter adapts a logger.Logger to use case ports.LoggerService
type LoggerAdapter struct {
	logger logger.Logger
}

// NewLoggerAdapter creates a new logger adapter
func NewLoggerAdapter(log logger.Logger) ports.LoggerService {
	return &LoggerAdapter{
		logger: log,
	}
}

// Info logs an info message
func (a *LoggerAdapter) Info(msg string, fields map[string]interface{}) {
	logFields := convertFields(fields)
	a.logger.Info(msg, logFields...)
}

// Warn logs a warning message
func (a *LoggerAdapter) Warn(msg string, fields map[string]interface{}) {
	logFields := convertFields(fields)
	a.logger.Warn(msg, logFields...)
}

// Error logs an error message
func (a *LoggerAdapter) Error(msg string, fields map[string]interface{}) {
	logFields := convertFields(fields)
	a.logger.Error(msg, logFields...)
}

// WithRequestID creates a new logger with request ID
func (a *LoggerAdapter) WithRequestID(requestID string) ports.LoggerService {
	return &LoggerAdapter{
		logger: a.logger.WithRequestID(requestID),
	}
}

// convertFields converts map[string]interface{} to []logger.Field
func convertFields(fields map[string]interface{}) []logger.Field {
	result := make([]logger.Field, 0, len(fields))
	for k, v := range fields {
		result = append(result, logger.NewField(k, v))
	}
	return result
}

