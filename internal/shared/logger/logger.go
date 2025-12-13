package logger

// Logger provides logging functionality
type Logger interface {
	Info(msg string, fields ...Field)
	Warn(msg string, fields ...Field)
	Error(msg string, fields ...Field)
	WithFields(fields ...Field) Logger
	WithRequestID(requestID string) Logger
	WithError(err error) Logger
}

// Field represents a log field
type Field struct {
	Key   string
	Value interface{}
}

// NewField creates a new log field
func NewField(key string, value interface{}) Field {
	return Field{Key: key, Value: value}
}

// Common field keys
const (
	FieldRequestID = "request_id"
	FieldUserID    = "user_id"
	FieldIPAddress = "ip_address"
	FieldUserAgent = "user_agent"
	FieldError     = "error"
	FieldOperation = "operation"
)

