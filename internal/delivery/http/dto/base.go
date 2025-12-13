package dto

import (
	"time"

	"github.com/google/uuid"
)

// BaseDTO provides common fields for DTOs
type BaseDTO struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TimestampDTO provides timestamp fields
type TimestampDTO struct {
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// IDDTO provides ID field
type IDDTO struct {
	ID uuid.UUID `json:"id"`
}

// PaginationRequest represents pagination parameters
type PaginationRequest struct {
	Page     int    `json:"page" form:"page" query:"page"`
	PageSize int    `json:"page_size" form:"page_size" query:"page_size"`
	SortBy   string `json:"sort_by" form:"sort_by" query:"sort_by"`
	SortDir  string `json:"sort_dir" form:"sort_dir" query:"sort_dir"` // "asc" or "desc"
}

// Validate validates pagination request
func (p *PaginationRequest) Validate() {
	if p.Page < 1 {
		p.Page = 1
	}
	if p.PageSize < 1 {
		p.PageSize = 10
	}
	if p.PageSize > 100 {
		p.PageSize = 100
	}
	if p.SortDir != "asc" && p.SortDir != "desc" {
		p.SortDir = "asc"
	}
}
