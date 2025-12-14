package service

import (
	"context"

	"github.com/google/uuid"

	"sso/internal/infrastructure/audit"
	domainerrors "sso/internal/shared/errors"
	uuidgen "sso/internal/shared/uuid"
	"sso/internal/usecase/ports"
)

// AuditServiceImpl implements AuditService
type AuditServiceImpl struct {
	auditLogger audit.AuditLogger
	uuidGen     uuidgen.Generator
	clock       ports.ClockService
}

// NewAuditService creates a new audit service implementation
func NewAuditService(
	auditLogger audit.AuditLogger,
	uuidGen uuidgen.Generator,
	clock ports.ClockService,
) ports.AuditService {
	return &AuditServiceImpl{
		auditLogger: auditLogger,
		uuidGen:     uuidGen,
		clock:       clock,
	}
}

// LogLogin logs a login attempt
func (s *AuditServiceImpl) LogLogin(ctx context.Context, userID uuid.UUID, success bool, ipAddress, userAgent string, errorMsg string) error {
	var userIDPtr *uuid.UUID
	// Only set userID if it's not nil (zero value)
	if userID != uuid.Nil {
		userIDPtr = &userID
	}

	event := audit.AuditEvent{
		ID:        s.uuidGen.New(),
		UserID:    userIDPtr,
		Action:    "login",
		Resource:  "auth",
		Success:   success,
		IPAddress: ipAddress,
		UserAgent: userAgent,
		Error:     errorMsg,
		Timestamp: s.clock.Now(),
	}

	err := s.auditLogger.LogEvent(ctx, event)
	if err != nil {
		return domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeInternal, "Failed to log login event", err)
	}

	return nil
}

// LogLogout logs a logout event
func (s *AuditServiceImpl) LogLogout(ctx context.Context, userID uuid.UUID, ipAddress, userAgent string) error {
	event := audit.AuditEvent{
		ID:        s.uuidGen.New(),
		UserID:    &userID,
		Action:    "logout",
		Resource:  "auth",
		Success:   true,
		IPAddress: ipAddress,
		UserAgent: userAgent,
		Timestamp: s.clock.Now(),
	}

	err := s.auditLogger.LogEvent(ctx, event)
	if err != nil {
		return domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeInternal, "Failed to log logout event", err)
	}

	return nil
}

// LogTokenRefresh logs a token refresh event
func (s *AuditServiceImpl) LogTokenRefresh(ctx context.Context, userID uuid.UUID, success bool, ipAddress, userAgent string, errorMsg string) error {
	var userIDPtr *uuid.UUID
	// Only set userID if it's not nil (zero value)
	if userID != uuid.Nil {
		userIDPtr = &userID
	}

	event := audit.AuditEvent{
		ID:        s.uuidGen.New(),
		UserID:    userIDPtr,
		Action:    "token_refresh",
		Resource:  "auth",
		Success:   success,
		IPAddress: ipAddress,
		UserAgent: userAgent,
		Error:     errorMsg,
		Timestamp: s.clock.Now(),
	}

	err := s.auditLogger.LogEvent(ctx, event)
	if err != nil {
		return domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeInternal, "Failed to log token refresh event", err)
	}

	return nil
}

// LogPasswordChange logs a password change event
func (s *AuditServiceImpl) LogPasswordChange(ctx context.Context, userID uuid.UUID, success bool, ipAddress, userAgent string, errorMsg string) error {
	var userIDPtr *uuid.UUID
	// Only set userID if it's not nil (zero value)
	if userID != uuid.Nil {
		userIDPtr = &userID
	}

	event := audit.AuditEvent{
		ID:        s.uuidGen.New(),
		UserID:    userIDPtr,
		Action:    "password_change",
		Resource:  "auth",
		Success:   success,
		IPAddress: ipAddress,
		UserAgent: userAgent,
		Error:     errorMsg,
		Timestamp: s.clock.Now(),
	}

	err := s.auditLogger.LogEvent(ctx, event)
	if err != nil {
		return domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeInternal, "Failed to log password change event", err)
	}

	return nil
}
