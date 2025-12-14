package http

import (
	"io"
	"time"
)

// HTTPResponse represents an HTTP response
type HTTPResponse struct {
	StatusCode int
	Headers    map[string][]string
	Body       []byte
	BodyReader io.ReadCloser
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

// WithBodyReader sets a custom body reader
func WithBodyReader(reader io.Reader) RequestOption {
	return func(opts *RequestOptions) {
		opts.BodyReader = reader
	}
}

