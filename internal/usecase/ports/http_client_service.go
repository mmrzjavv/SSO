package ports

import (
	"context"
	"io"
	"time"
)

// HTTPClientService provides HTTP client operations for making API calls
// This is a utility service that can be used throughout the application
type HTTPClientService interface {
	// Get performs a GET request
	Get(ctx context.Context, url string, options ...RequestOption) (*HTTPResponse, error)

	// Post performs a POST request
	Post(ctx context.Context, url string, body interface{}, options ...RequestOption) (*HTTPResponse, error)

	// Put performs a PUT request
	Put(ctx context.Context, url string, body interface{}, options ...RequestOption) (*HTTPResponse, error)

	// Patch performs a PATCH request
	Patch(ctx context.Context, url string, body interface{}, options ...RequestOption) (*HTTPResponse, error)

	// Delete performs a DELETE request
	Delete(ctx context.Context, url string, options ...RequestOption) (*HTTPResponse, error)

	// Do performs a custom HTTP request with full control
	Do(ctx context.Context, method, url string, body interface{}, options ...RequestOption) (*HTTPResponse, error)
}

// HTTPResponse represents an HTTP response
type HTTPResponse struct {
	StatusCode int
	Headers    map[string][]string
	Body       []byte
	BodyReader io.ReadCloser // For streaming responses
}

// RequestOption is a function that modifies HTTP request options
type RequestOption func(*RequestOptions)

// RequestOptions holds all request configuration
type RequestOptions struct {
	Headers     map[string]string
	QueryParams map[string]string
	Timeout     time.Duration
	ContentType string
	BasicAuth   *BasicAuth
	BearerToken string
	BodyReader  io.Reader
}

// BasicAuth holds basic authentication credentials
type BasicAuth struct {
	Username string
	Password string
}

// WithHeaders adds custom headers to the request
func WithHeaders(headers map[string]string) RequestOption {
	return func(opts *RequestOptions) {
		if opts.Headers == nil {
			opts.Headers = make(map[string]string)
		}
		for k, v := range headers {
			opts.Headers[k] = v
		}
	}
}

// WithHeader adds a single header to the request
func WithHeader(key, value string) RequestOption {
	return func(opts *RequestOptions) {
		if opts.Headers == nil {
			opts.Headers = make(map[string]string)
		}
		opts.Headers[key] = value
	}
}

// WithQueryParams adds query parameters to the request
func WithQueryParams(params map[string]string) RequestOption {
	return func(opts *RequestOptions) {
		if opts.QueryParams == nil {
			opts.QueryParams = make(map[string]string)
		}
		for k, v := range params {
			opts.QueryParams[k] = v
		}
	}
}

// WithQueryParam adds a single query parameter to the request
func WithQueryParam(key, value string) RequestOption {
	return func(opts *RequestOptions) {
		if opts.QueryParams == nil {
			opts.QueryParams = make(map[string]string)
		}
		opts.QueryParams[key] = value
	}
}

// WithTimeout sets the request timeout
func WithTimeout(timeout time.Duration) RequestOption {
	return func(opts *RequestOptions) {
		opts.Timeout = timeout
	}
}

// WithContentType sets the Content-Type header
func WithContentType(contentType string) RequestOption {
	return func(opts *RequestOptions) {
		opts.ContentType = contentType
	}
}

// WithBasicAuth sets basic authentication
func WithBasicAuth(username, password string) RequestOption {
	return func(opts *RequestOptions) {
		opts.BasicAuth = &BasicAuth{
			Username: username,
			Password: password,
		}
	}
}

// WithBearerToken sets Bearer token authentication
func WithBearerToken(token string) RequestOption {
	return func(opts *RequestOptions) {
		opts.BearerToken = token
	}
}

// WithBodyReader sets a custom body reader (for streaming or custom body types)
func WithBodyReader(reader io.Reader) RequestOption {
	return func(opts *RequestOptions) {
		opts.BodyReader = reader
	}
}

