package logger

import (
	"log"

	"sso/internal/shared/logger"
)

// SimpleLogger is a basic logger implementation for startup
type SimpleLogger struct{}

// NewSimpleLogger creates a new SimpleLogger instance
func NewSimpleLogger() *SimpleLogger {
	return &SimpleLogger{}
}

func (l *SimpleLogger) Info(msg string, fields ...logger.Field) {
	log.Printf("[INFO] %s", msg)
}

func (l *SimpleLogger) Warn(msg string, fields ...logger.Field) {
	log.Printf("[WARN] %s", msg)
}

func (l *SimpleLogger) Error(msg string, fields ...logger.Field) {
	log.Printf("[ERROR] %s", msg)
}

func (l *SimpleLogger) WithFields(fields ...logger.Field) logger.Logger {
	return l
}

func (l *SimpleLogger) WithRequestID(requestID string) logger.Logger {
	return l
}

func (l *SimpleLogger) WithError(err error) logger.Logger {
	return l
}
