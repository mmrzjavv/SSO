package audit

import (
	"time"

	"github.com/google/uuid"
)

// AuditEvent represents an audit log event
type AuditEvent struct {
	ID          uuid.UUID
	UserID      *uuid.UUID
	Action      string
	Resource    string
	ResourceID  *uuid.UUID
	IPAddress   string
	UserAgent   string
	RequestID   string
	Metadata    map[string]interface{}
	Success     bool
	Error       string
	Timestamp   time.Time
}

// AuditFilters provides filtering options for audit queries
type AuditFilters struct {
	UserID     *uuid.UUID
	Action     string
	Resource   string
	ResourceID *uuid.UUID
	StartDate  *time.Time
	EndDate    *time.Time
	Success    *bool
	Limit      int
	Offset     int
}

