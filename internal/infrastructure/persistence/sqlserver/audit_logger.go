package sqlserver

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"github.com/google/uuid"

	"sso/internal/infrastructure/audit"
)

// AuditLogger implements audit.AuditLogger for SQL Server
type AuditLogger struct {
	db Connection
}

// NewAuditLogger creates a new audit logger
func NewAuditLogger(db Connection) audit.AuditLogger {
	return &AuditLogger{db: db}
}

// LogEvent logs an audit event
func (l *AuditLogger) LogEvent(ctx context.Context, event audit.AuditEvent) error {
	var metadataJSON sql.NullString
	if event.Metadata != nil {
		metadataBytes, err := json.Marshal(event.Metadata)
		if err == nil {
			metadataJSON = sql.NullString{String: string(metadataBytes), Valid: true}
		}
	}

	query := `
		INSERT INTO audit_events (id, user_id, action, resource, resource_id, ip_address, user_agent, request_id, metadata, success, error, timestamp)
		VALUES (@p1, @p2, @p3, @p4, @p5, @p6, @p7, @p8, @p9, @p10, @p11, @p12)
	`

	_, err := l.db.GetDB().ExecContext(ctx, query,
		event.ID,
		toNullUUIDPtr(event.UserID),
		event.Action,
		event.Resource,
		toNullUUIDPtr(event.ResourceID),
		toNullString(event.IPAddress),
		toNullString(event.UserAgent),
		toNullString(event.RequestID),
		metadataJSON,
		event.Success,
		toNullString(event.Error),
		event.Timestamp,
	)
	return err
}

// LogAction logs a simple action
func (l *AuditLogger) LogAction(ctx context.Context, userID *uuid.UUID, action, resource string, resourceID *uuid.UUID) error {
	event := audit.AuditEvent{
		ID:         uuid.New(),
		UserID:     userID,
		Action:     action,
		Resource:   resource,
		ResourceID: resourceID,
		Success:    true,
		Timestamp:  time.Now(),
	}
	return l.LogEvent(ctx, event)
}

// GetEvents retrieves audit events with filters
func (l *AuditLogger) GetEvents(ctx context.Context, filters audit.AuditFilters) ([]audit.AuditEvent, error) {
	query := `SELECT id, user_id, action, resource, resource_id, ip_address, user_agent, request_id, metadata, success, error, timestamp
	          FROM audit_events WHERE 1=1`
	args := []interface{}{}
	argIndex := 1

	if filters.UserID != nil {
		query += ` AND user_id = @p` + string(rune('0'+argIndex))
		args = append(args, *filters.UserID)
		argIndex++
	}
	if filters.Action != "" {
		query += ` AND action = @p` + string(rune('0'+argIndex))
		args = append(args, filters.Action)
		argIndex++
	}
	if filters.Resource != "" {
		query += ` AND resource = @p` + string(rune('0'+argIndex))
		args = append(args, filters.Resource)
		argIndex++
	}
	if filters.ResourceID != nil {
		query += ` AND resource_id = @p` + string(rune('0'+argIndex))
		args = append(args, *filters.ResourceID)
		argIndex++
	}
	if filters.StartDate != nil {
		query += ` AND timestamp >= @p` + string(rune('0'+argIndex))
		args = append(args, *filters.StartDate)
		argIndex++
	}
	if filters.EndDate != nil {
		query += ` AND timestamp <= @p` + string(rune('0'+argIndex))
		args = append(args, *filters.EndDate)
		argIndex++
	}
	if filters.Success != nil {
		query += ` AND success = @p` + string(rune('0'+argIndex))
		args = append(args, *filters.Success)
		argIndex++
	}

	query += ` ORDER BY timestamp DESC`

	if filters.Limit > 0 {
		query += ` OFFSET @p` + string(rune('0'+argIndex)) + ` ROWS FETCH NEXT @p` + string(rune('0'+argIndex+1)) + ` ROWS ONLY`
		args = append(args, filters.Offset, filters.Limit)
	}

	rows, err := l.db.GetDB().QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []audit.AuditEvent
	for rows.Next() {
		var event audit.AuditEvent
		var userID, resourceID sql.NullString
		var ipAddress, userAgent, requestID, errorMsg sql.NullString
		var metadataJSON sql.NullString

		err := rows.Scan(
			&event.ID,
			&userID,
			&event.Action,
			&event.Resource,
			&resourceID,
			&ipAddress,
			&userAgent,
			&requestID,
			&metadataJSON,
			&event.Success,
			&errorMsg,
			&event.Timestamp,
		)
		if err != nil {
			return nil, err
		}

		if userID.Valid {
			if uid, err := uuid.Parse(userID.String); err == nil {
				event.UserID = &uid
			}
		}
		if resourceID.Valid {
			if rid, err := uuid.Parse(resourceID.String); err == nil {
				event.ResourceID = &rid
			}
		}
		if ipAddress.Valid {
			event.IPAddress = ipAddress.String
		}
		if userAgent.Valid {
			event.UserAgent = userAgent.String
		}
		if requestID.Valid {
			event.RequestID = requestID.String
		}
		if errorMsg.Valid {
			event.Error = errorMsg.String
		}
		if metadataJSON.Valid {
			json.Unmarshal([]byte(metadataJSON.String), &event.Metadata)
		}

		events = append(events, event)
	}

	return events, rows.Err()
}

// GetEventsByUser retrieves audit events for a user
func (l *AuditLogger) GetEventsByUser(ctx context.Context, userID uuid.UUID, limit int) ([]audit.AuditEvent, error) {
	filters := audit.AuditFilters{
		UserID: &userID,
		Limit:  limit,
	}
	return l.GetEvents(ctx, filters)
}

// GetEventsByResource retrieves audit events for a resource
func (l *AuditLogger) GetEventsByResource(ctx context.Context, resource string, resourceID uuid.UUID, limit int) ([]audit.AuditEvent, error) {
	filters := audit.AuditFilters{
		Resource:   resource,
		ResourceID: &resourceID,
		Limit:      limit,
	}
	return l.GetEvents(ctx, filters)
}
