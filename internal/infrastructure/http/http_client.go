package http

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"sso/internal/shared/logger"
	"sso/internal/usecase/ports"
)

// HTTPClient implements HTTPClientService interface
type HTTPClient struct {
	client  *http.Client
	logger  logger.Logger
	baseURL string
}

// Config holds HTTP client configuration
type Config struct {
	BaseURL    string        // Base URL for all requests (optional)
	Timeout    time.Duration // Default timeout for requests
	MaxRetries int           // Maximum number of retries (default: 0)
	Logger     logger.Logger // Logger for request/response logging
}

// NewHTTPClient creates a new HTTP client
func NewHTTPClient(cfg Config) ports.HTTPClientService {
	timeout := cfg.Timeout
	if timeout == 0 {
		timeout = 30 * time.Second // Default timeout
	}

	client := &http.Client{
		Timeout: timeout,
		Transport: &http.Transport{
			MaxIdleConns:        100,
			MaxIdleConnsPerHost: 10,
			IdleConnTimeout:     90 * time.Second,
		},
	}

	return &HTTPClient{
		client:  client,
		logger:  cfg.Logger,
		baseURL: cfg.BaseURL,
	}
}

// Get performs a GET request
func (c *HTTPClient) Get(ctx context.Context, requestURL string, options ...ports.RequestOption) (*ports.HTTPResponse, error) {
	return c.Do(ctx, http.MethodGet, requestURL, nil, options...)
}

// Post performs a POST request
func (c *HTTPClient) Post(ctx context.Context, requestURL string, body interface{}, options ...ports.RequestOption) (*ports.HTTPResponse, error) {
	return c.Do(ctx, http.MethodPost, requestURL, body, options...)
}

// Put performs a PUT request
func (c *HTTPClient) Put(ctx context.Context, requestURL string, body interface{}, options ...ports.RequestOption) (*ports.HTTPResponse, error) {
	return c.Do(ctx, http.MethodPut, requestURL, body, options...)
}

// Patch performs a PATCH request
func (c *HTTPClient) Patch(ctx context.Context, requestURL string, body interface{}, options ...ports.RequestOption) (*ports.HTTPResponse, error) {
	return c.Do(ctx, http.MethodPatch, requestURL, body, options...)
}

// Delete performs a DELETE request
func (c *HTTPClient) Delete(ctx context.Context, requestURL string, options ...ports.RequestOption) (*ports.HTTPResponse, error) {
	return c.Do(ctx, http.MethodDelete, requestURL, nil, options...)
}

// Do performs a custom HTTP request with full control
func (c *HTTPClient) Do(ctx context.Context, method, requestURL string, body interface{}, options ...ports.RequestOption) (*ports.HTTPResponse, error) {
	// Build full URL
	fullURL := requestURL
	if c.baseURL != "" && !strings.HasPrefix(requestURL, "http://") && !strings.HasPrefix(requestURL, "https://") {
		fullURL = strings.TrimSuffix(c.baseURL, "/") + "/" + strings.TrimPrefix(requestURL, "/")
	}

	// Parse options
	opts := &ports.RequestOptions{}
	for _, opt := range options {
		opt(opts)
	}

	// Add query parameters
	if len(opts.QueryParams) > 0 {
		parsedURL, err := url.Parse(fullURL)
		if err != nil {
			return nil, fmt.Errorf("invalid URL: %w", err)
		}
		query := parsedURL.Query()
		for k, v := range opts.QueryParams {
			query.Set(k, v)
		}
		parsedURL.RawQuery = query.Encode()
		fullURL = parsedURL.String()
	}

	// Prepare request body
	var bodyReader io.Reader
	if opts.BodyReader != nil {
		bodyReader = opts.BodyReader
	} else if body != nil {
		bodyBytes, err := c.prepareBody(body, opts.ContentType)
		if err != nil {
			return nil, fmt.Errorf("failed to prepare request body: %w", err)
		}
		bodyReader = bytes.NewReader(bodyBytes)
	}

	// Create request
	req, err := http.NewRequestWithContext(ctx, method, fullURL, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	if opts.ContentType != "" {
		req.Header.Set("Content-Type", opts.ContentType)
	} else if body != nil && opts.BodyReader == nil {
		req.Header.Set("Content-Type", "application/json")
	}

	// Add custom headers
	for k, v := range opts.Headers {
		req.Header.Set(k, v)
	}

	// Set authentication
	if opts.BasicAuth != nil {
		req.SetBasicAuth(opts.BasicAuth.Username, opts.BasicAuth.Password)
	}
	if opts.BearerToken != "" {
		req.Header.Set("Authorization", "Bearer "+opts.BearerToken)
	}

	// Log request if logger is available
	if c.logger != nil {
		c.logger.Info("HTTP request",
			logger.NewField("method", method),
			logger.NewField("url", fullURL),
		)
	}

	// Create client with custom timeout if specified
	client := c.client
	if opts.Timeout > 0 {
		client = &http.Client{
			Timeout: opts.Timeout,
			Transport: c.client.Transport,
		}
	}

	// Execute request
	resp, err := client.Do(req)
	if err != nil {
		if c.logger != nil {
			c.logger.Error("HTTP request failed",
				logger.NewField("method", method),
				logger.NewField("url", fullURL),
				logger.NewField("error", err.Error()),
			)
		}
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	// Read response body
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	// Log response if logger is available
	if c.logger != nil {
		c.logger.Info("HTTP response",
			logger.NewField("method", method),
			logger.NewField("url", fullURL),
			logger.NewField("status_code", resp.StatusCode),
			logger.NewField("body_length", len(bodyBytes)),
		)
	}

	// Convert headers
	headers := make(map[string][]string)
	for k, v := range resp.Header {
		headers[k] = v
	}

	return &ports.HTTPResponse{
		StatusCode: resp.StatusCode,
		Headers:    headers,
		Body:       bodyBytes,
	}, nil
}

// prepareBody converts the body to bytes based on content type
func (c *HTTPClient) prepareBody(body interface{}, contentType string) ([]byte, error) {
	// If body is already bytes, return as is
	if bodyBytes, ok := body.([]byte); ok {
		return bodyBytes, nil
	}

	// If body is a string, return as bytes
	if bodyStr, ok := body.(string); ok {
		return []byte(bodyStr), nil
	}

	// If body is an io.Reader, read it
	if reader, ok := body.(io.Reader); ok {
		return io.ReadAll(reader)
	}

	// Default to JSON encoding
	if contentType == "" || contentType == "application/json" {
		return json.Marshal(body)
	}

	// For form data
	if contentType == "application/x-www-form-urlencoded" {
		if formData, ok := body.(map[string]string); ok {
			values := url.Values{}
			for k, v := range formData {
				values.Set(k, v)
			}
			return []byte(values.Encode()), nil
		}
	}

	// Try to marshal as JSON as fallback
	return json.Marshal(body)
}

