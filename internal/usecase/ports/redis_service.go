package ports

import (
	"context"
	"time"
)

// RedisService provides Redis operations for caching and key-value storage
// This is a utility service that can be used throughout the application
type RedisService interface {
	// Get retrieves a value by key
	Get(ctx context.Context, key string) (string, error)

	// Set stores a key-value pair
	Set(ctx context.Context, key string, value string) error

	// SetWithExpiry stores a key-value pair with expiration time
	SetWithExpiry(ctx context.Context, key string, value string, expiration time.Duration) error

	// Delete removes a key from Redis
	Delete(ctx context.Context, key string) error

	// DeleteMultiple removes multiple keys from Redis
	DeleteMultiple(ctx context.Context, keys ...string) error

	// Exists checks if a key exists in Redis
	Exists(ctx context.Context, key string) (bool, error)

	// Expire sets expiration time for an existing key
	Expire(ctx context.Context, key string, expiration time.Duration) error

	// TTL returns the remaining time to live of a key
	TTL(ctx context.Context, key string) (time.Duration, error)

	// Increment increments the integer value of a key by 1
	Increment(ctx context.Context, key string) (int64, error)

	// IncrementBy increments the integer value of a key by the given amount
	IncrementBy(ctx context.Context, key string, value int64) (int64, error)

	// Decrement decrements the integer value of a key by 1
	Decrement(ctx context.Context, key string) (int64, error)

	// DecrementBy decrements the integer value of a key by the given amount
	DecrementBy(ctx context.Context, key string, value int64) (int64, error)

	// GetSet atomically sets a key to a value and returns the old value
	GetSet(ctx context.Context, key string, value string) (string, error)

	// Ping checks the connection to Redis
	Ping(ctx context.Context) error

	// Close closes the Redis connection
	Close() error
}


