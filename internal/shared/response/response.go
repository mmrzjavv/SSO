package response

import (
	"encoding/json"
	"time"

	"sso/internal/shared/clock"
)

// Meta contains metadata for the response
type Meta struct {
	Timestamp time.Time `json:"timestamp"`
}

// Response represents the global API response format
type Response[T any] struct {
	Success   bool     `json:"success"`
	Status    int      `json:"status"`
	Operation string   `json:"operation"`
	Messages  []string `json:"messages"`
	List      []T      `json:"list,omitempty"`
	Object    *T       `json:"object,omitempty"`
	Meta      Meta     `json:"meta"`
}

// NewSuccess creates a successful response with an object using Clock
func NewSuccess[T any](clock clock.Clock, status int, operation string, object *T) *Response[T] {
	return &Response[T]{
		Success:   true,
		Status:    status,
		Operation: operation,
		Messages:  []string{},
		Object:    object,
		Meta: Meta{
			Timestamp: clock.Now(),
		},
	}
}

// NewSuccessList creates a successful response with a list using Clock
func NewSuccessList[T any](clock clock.Clock, status int, operation string, list []T) *Response[T] {
	return &Response[T]{
		Success:   true,
		Status:    status,
		Operation: operation,
		Messages:  []string{},
		List:      list,
		Meta: Meta{
			Timestamp: clock.Now(),
		},
	}
}

// NewError creates an error response using Clock
func NewError[T any](clock clock.Clock, status int, operation string, messages ...string) *Response[T] {
	return &Response[T]{
		Success:   false,
		Status:    status,
		Operation: operation,
		Messages:  messages,
		Meta: Meta{
			Timestamp: clock.Now(),
		},
	}
}

// AddMessage adds a message to the response
func (r *Response[T]) AddMessage(message string) {
	r.Messages = append(r.Messages, message)
}

// MarshalJSON customizes JSON marshaling to handle empty slices and nil pointers
func (r *Response[T]) MarshalJSON() ([]byte, error) {
	type Alias Response[T]
	aux := &struct {
		*Alias
		List   []T `json:"list,omitempty"`
		Object *T  `json:"object,omitempty"`
	}{
		Alias:  (*Alias)(r),
		List:   r.List,
		Object: r.Object,
	}

	if len(r.List) == 0 {
		aux.List = nil
	}

	return json.Marshal(aux)
}
