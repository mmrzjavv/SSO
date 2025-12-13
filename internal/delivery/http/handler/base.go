package handler

import (
	"context"
	"net/http"

	"github.com/google/uuid"

	"sso/internal/delivery/http/dto"
	"sso/internal/shared/response"
)

// BaseHandler provides common handler functionality
type BaseHandler struct {
	// Add common dependencies here (logger, validator, etc.)
}

// NewBaseHandler creates a new BaseHandler
func NewBaseHandler() *BaseHandler {
	return &BaseHandler{}
}

// ParseUUID parses a UUID from a string
func (h *BaseHandler) ParseUUID(s string) (uuid.UUID, error) {
	return uuid.Parse(s)
}

// ParsePaginationRequest parses pagination from request
func (h *BaseHandler) ParsePaginationRequest(r *http.Request) dto.PaginationRequest {
	// This will be implemented based on the HTTP framework used
	// For now, it's a placeholder
	return dto.PaginationRequest{
		Page:     1,
		PageSize: 10,
		SortBy:   "created_at",
		SortDir:  "desc",
	}
}

// SendSuccess sends a successful response
func (h *BaseHandler) SendSuccess(w http.ResponseWriter, status int, operation string, data interface{}) {
	// Implementation depends on HTTP framework
	// This is a placeholder
}

// SendSuccessList sends a successful list response
func (h *BaseHandler) SendSuccessList(w http.ResponseWriter, status int, operation string, list interface{}) {
	// Implementation depends on HTTP framework
	// This is a placeholder
}

// SendError sends an error response
func (h *BaseHandler) SendError(w http.ResponseWriter, status int, operation string, messages ...string) {
	// Implementation depends on HTTP framework
	// This is a placeholder
}

// HandlerFunc represents a handler function with context
type HandlerFunc func(ctx context.Context, w http.ResponseWriter, r *http.Request) error

// ResponseWriter wraps http.ResponseWriter with additional functionality
type ResponseWriter interface {
	http.ResponseWriter
	JSON(status int, data *response.Response[interface{}]) error
}

