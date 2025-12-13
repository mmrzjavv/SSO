package ports

// LoggerService provides logging functionality for use cases
type LoggerService interface {
	Info(msg string, fields map[string]interface{})
	Warn(msg string, fields map[string]interface{})
	Error(msg string, fields map[string]interface{})
	WithRequestID(requestID string) LoggerService
}


