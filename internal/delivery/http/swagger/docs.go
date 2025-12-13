// Package swagger provides OpenAPI/Swagger documentation
package swagger

// GlobalResponse represents the global API response format
// @Description Global API response envelope
type GlobalResponse[T any] struct {
	Success   bool     `json:"success" example:"true"`
	Status    int      `json:"status" example:"200"`
	Operation string   `json:"operation" example:"login"`
	Messages  []string `json:"messages" example:"[]"`
	List      []T      `json:"list,omitempty"`
	Object    *T       `json:"object,omitempty"`
	Meta      Meta     `json:"meta"`
}

// Meta represents response metadata
type Meta struct {
	Timestamp string `json:"timestamp" example:"2025-12-13T16:19:14.617043+03:30"`
}

// ErrorResponse represents an error response
// @Description Error response with Persian message
type ErrorResponse struct {
	Success   bool     `json:"success" example:"false"`
	Status    int      `json:"status" example:"401"`
	Operation string   `json:"operation" example:"login"`
	Messages  []string `json:"messages" example:"[\"نام کاربری یا رمز عبور اشتباه است\"]"`
	List      []interface{} `json:"list"`
	Object    *interface{}  `json:"object"`
	Meta      Meta     `json:"meta"`
}


