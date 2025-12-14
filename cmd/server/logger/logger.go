package logger

import (
	"fmt"
	"log"
	"strings"

	"sso/internal/shared/logger"
)

// SimpleLogger is a basic logger implementation for startup
type SimpleLogger struct {
	fields    []logger.Field
	requestID string
}

// NewSimpleLogger creates a new SimpleLogger instance
func NewSimpleLogger() *SimpleLogger {
	return &SimpleLogger{}
}

// formatMessage formats log message with level, request ID, and fields
func (l *SimpleLogger) formatMessage(level, msg string, fields ...logger.Field) string {
	var parts []string
	parts = append(parts, fmt.Sprintf("[%s]", level))

	if l.requestID != "" {
		parts = append(parts, fmt.Sprintf("[RequestID:%s]", l.requestID))
	}

	parts = append(parts, msg)

	allFields := append(l.fields, fields...)
	if len(allFields) > 0 {
		var fieldParts []string
		for _, field := range allFields {
			fieldParts = append(fieldParts, fmt.Sprintf("%s=%v", field.Key, field.Value))
		}
		parts = append(parts, fmt.Sprintf("| %s", strings.Join(fieldParts, ", ")))
	}

	return strings.Join(parts, " ")
}

// Info logs an informational message
func (l *SimpleLogger) Info(msg string, fields ...logger.Field) {
	log.Printf("%s", l.formatMessage("INFO", msg, fields...))
}

// Warn logs a warning message
func (l *SimpleLogger) Warn(msg string, fields ...logger.Field) {
	log.Printf("%s", l.formatMessage("WARN", msg, fields...))
}

// Error logs an error message
func (l *SimpleLogger) Error(msg string, fields ...logger.Field) {
	log.Printf("%s", l.formatMessage("ERROR", msg, fields...))
}

// WithFields returns a new logger with additional fields
func (l *SimpleLogger) WithFields(fields ...logger.Field) logger.Logger {
	return &SimpleLogger{
		fields:    append(l.fields, fields...),
		requestID: l.requestID,
	}
}

// WithRequestID returns a new logger with request ID
func (l *SimpleLogger) WithRequestID(requestID string) logger.Logger {
	return &SimpleLogger{
		fields:    l.fields,
		requestID: requestID,
	}
}

// WithError returns a new logger with error field
func (l *SimpleLogger) WithError(err error) logger.Logger {
	if err == nil {
		return l
	}
	return l.WithFields(logger.NewField(logger.FieldError, err.Error()))
}
