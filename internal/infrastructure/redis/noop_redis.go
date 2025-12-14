package redis

import (
	"context"
	"fmt"
	"sync"
	"time"

	"sso/internal/usecase/ports"
)

// NoOpRedisClient is an in-memory Redis client that implements RedisService
// It stores data in memory with expiration support. It's used when Redis is not available or not configured.
type NoOpRedisClient struct {
	data        map[string]item
	mu          sync.RWMutex
	stopCleanup chan struct{}
}

type item struct {
	value     string
	expiresAt *time.Time
}

// NewNoOpRedisClient creates a new in-memory Redis client
func NewNoOpRedisClient() ports.RedisService {
	client := &NoOpRedisClient{
		data:        make(map[string]item),
		stopCleanup: make(chan struct{}),
	}
	// Start background cleanup goroutine to remove expired keys
	go client.cleanupExpired()
	return client
}

// cleanupExpired periodically removes expired keys
func (n *NoOpRedisClient) cleanupExpired() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			n.mu.Lock()
			now := time.Now()
			for key, val := range n.data {
				if val.expiresAt != nil && now.After(*val.expiresAt) {
					delete(n.data, key)
				}
			}
			n.mu.Unlock()
		case <-n.stopCleanup:
			return
		}
	}
}

// Get retrieves a value by key, returns error if key doesn't exist or expired
func (n *NoOpRedisClient) Get(ctx context.Context, key string) (string, error) {
	n.mu.Lock()
	defer n.mu.Unlock()

	val, exists := n.data[key]
	if !exists {
		return "", fmt.Errorf("key not found: %s", key)
	}

	// Check if expired
	if val.expiresAt != nil && time.Now().After(*val.expiresAt) {
		// Key expired, delete it
		delete(n.data, key)
		return "", fmt.Errorf("key not found: %s", key)
	}

	return val.value, nil
}

// Set stores a key-value pair (no expiration)
func (n *NoOpRedisClient) Set(ctx context.Context, key string, value string) error {
	return n.SetWithExpiry(ctx, key, value, 0)
}

// SetWithExpiry stores a key-value pair with expiration time
func (n *NoOpRedisClient) SetWithExpiry(ctx context.Context, key string, value string, expiration time.Duration) error {
	n.mu.Lock()
	defer n.mu.Unlock()

	item := item{value: value}
	if expiration > 0 {
		expiresAt := time.Now().Add(expiration)
		item.expiresAt = &expiresAt
	}

	n.data[key] = item
	return nil
}

// Delete removes a key from memory
func (n *NoOpRedisClient) Delete(ctx context.Context, key string) error {
	return n.DeleteMultiple(ctx, key)
}

// DeleteMultiple removes multiple keys from memory
func (n *NoOpRedisClient) DeleteMultiple(ctx context.Context, keys ...string) error {
	if len(keys) == 0 {
		return nil
	}

	n.mu.Lock()
	defer n.mu.Unlock()

	for _, key := range keys {
		delete(n.data, key)
	}
	return nil
}

// Exists checks if a key exists in memory (and is not expired)
func (n *NoOpRedisClient) Exists(ctx context.Context, key string) (bool, error) {
	n.mu.Lock()
	defer n.mu.Unlock()

	val, exists := n.data[key]
	if !exists {
		return false, nil
	}

	// Check if expired
	if val.expiresAt != nil && time.Now().After(*val.expiresAt) {
		// Key expired, delete it
		delete(n.data, key)
		return false, nil
	}

	return true, nil
}

// Expire sets expiration time for an existing key
func (n *NoOpRedisClient) Expire(ctx context.Context, key string, expiration time.Duration) error {
	n.mu.Lock()
	defer n.mu.Unlock()

	val, exists := n.data[key]
	if !exists {
		return fmt.Errorf("key not found: %s", key)
	}

	if expiration > 0 {
		expiresAt := time.Now().Add(expiration)
		val.expiresAt = &expiresAt
		n.data[key] = val
	} else {
		val.expiresAt = nil
		n.data[key] = val
	}

	return nil
}

// TTL returns the remaining time to live of a key
func (n *NoOpRedisClient) TTL(ctx context.Context, key string) (time.Duration, error) {
	n.mu.Lock()
	defer n.mu.Unlock()

	val, exists := n.data[key]
	if !exists {
		return -1, nil
	}

	if val.expiresAt == nil {
		return -1, nil // No expiration
	}

	ttl := time.Until(*val.expiresAt)
	if ttl <= 0 {
		// Key expired, delete it
		delete(n.data, key)
		return -2, nil // Expired
	}

	return ttl, nil
}

// Increment increments the integer value of a key by 1
func (n *NoOpRedisClient) Increment(ctx context.Context, key string) (int64, error) {
	return n.IncrementBy(ctx, key, 1)
}

// IncrementBy increments the integer value of a key by the given amount
func (n *NoOpRedisClient) IncrementBy(ctx context.Context, key string, value int64) (int64, error) {
	n.mu.Lock()
	defer n.mu.Unlock()

	val, exists := n.data[key]
	var currentValue int64 = 0
	if exists {
		fmt.Sscanf(val.value, "%d", &currentValue)
	}

	newValue := currentValue + value
	val.value = fmt.Sprintf("%d", newValue)
	n.data[key] = val

	return newValue, nil
}

// Decrement decrements the integer value of a key by 1
func (n *NoOpRedisClient) Decrement(ctx context.Context, key string) (int64, error) {
	return n.DecrementBy(ctx, key, 1)
}

// DecrementBy decrements the integer value of a key by the given amount
func (n *NoOpRedisClient) DecrementBy(ctx context.Context, key string, value int64) (int64, error) {
	return n.IncrementBy(ctx, key, -value)
}

// GetSet atomically sets a key to a value and returns the old value
func (n *NoOpRedisClient) GetSet(ctx context.Context, key string, value string) (string, error) {
	n.mu.Lock()
	defer n.mu.Unlock()

	oldVal, exists := n.data[key]
	if !exists {
		// Key didn't exist, set it and return empty string
		n.data[key] = item{value: value}
		return "", nil
	}

	// Set new value and return old value
	n.data[key] = item{value: value, expiresAt: oldVal.expiresAt}
	return oldVal.value, nil
}

// Ping always succeeds (no-op)
func (n *NoOpRedisClient) Ping(ctx context.Context) error {
	return nil
}

// Close stops the cleanup goroutine and clears all data
func (n *NoOpRedisClient) Close() error {
	select {
	case <-n.stopCleanup:
		// Already closed
	default:
		close(n.stopCleanup)
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	n.data = make(map[string]item)
	return nil
}
