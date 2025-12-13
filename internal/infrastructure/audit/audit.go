package audit

import (
	"context"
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

// AuditLogger handles audit logging
type AuditLogger interface {
	LogEvent(ctx context.Context, event AuditEvent) error
	LogAction(ctx context.Context, userID *uuid.UUID, action, resource string, resourceID *uuid.UUID) error
	GetEvents(ctx context.Context, filters AuditFilters) ([]AuditEvent, error)
	GetEventsByUser(ctx context.Context, userID uuid.UUID, limit int) ([]AuditEvent, error)
	GetEventsByResource(ctx context.Context, resource string, resourceID uuid.UUID, limit int) ([]AuditEvent, error)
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

