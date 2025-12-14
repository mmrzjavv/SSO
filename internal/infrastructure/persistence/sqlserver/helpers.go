package sqlserver

import (
	"database/sql"
	"time"

	"github.com/google/uuid"
)

// Helper functions for SQL Server type conversions

// toNullTime converts *time.Time to sql.NullTime
func toNullTime(t *time.Time) sql.NullTime {
	if t == nil {
		return sql.NullTime{Valid: false}
	}
	return sql.NullTime{Time: *t, Valid: true}
}

// toNullString converts string to sql.NullString
func toNullString(s string) sql.NullString {
	if s == "" {
		return sql.NullString{Valid: false}
	}
	return sql.NullString{String: s, Valid: true}
}

// toNullStringPtr converts *string to sql.NullString
func toNullStringPtr(s *string) sql.NullString {
	if s == nil || *s == "" {
		return sql.NullString{Valid: false}
	}
	return sql.NullString{String: *s, Valid: true}
}

// toNullUUIDPtr converts *uuid.UUID to sql.NullString
func toNullUUIDPtr(u *uuid.UUID) sql.NullString {
	if u == nil {
		return sql.NullString{Valid: false}
	}
	return sql.NullString{String: u.String(), Valid: true}
}

