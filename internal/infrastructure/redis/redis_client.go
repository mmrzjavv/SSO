package redis

import (
	"context"
	"fmt"
	"time"

	redisclient "github.com/redis/go-redis/v9"

	"sso/internal/usecase/ports"
)

// RedisClient implements RedisService interface
type RedisClient struct {
	client *redisclient.Client
}

// Config holds Redis connection configuration
type Config struct {
	Address  string // Redis server address (e.g., "localhost:6379" or "redis:6379")
	Password string // Redis password (empty if no password)
	DB       int    // Redis database number (default: 0)
}

// NewRedisClient creates a new Redis client
func NewRedisClient(cfg Config) (ports.RedisService, error) {
	client := redisclient.NewClient(&redisclient.Options{
		Addr:     cfg.Address,
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	return &RedisClient{
		client: client,
	}, nil
}

// Get retrieves a value by key
func (r *RedisClient) Get(ctx context.Context, key string) (string, error) {
	val, err := r.client.Get(ctx, key).Result()
	if err == redisclient.Nil {
		return "", fmt.Errorf("key not found: %s", key)
	}
	if err != nil {
		return "", fmt.Errorf("failed to get key %s: %w", key, err)
	}
	return val, nil
}

// Set stores a key-value pair
func (r *RedisClient) Set(ctx context.Context, key string, value string) error {
	return r.SetWithExpiry(ctx, key, value, 0)
}

// SetWithExpiry stores a key-value pair with expiration time
func (r *RedisClient) SetWithExpiry(ctx context.Context, key string, value string, expiration time.Duration) error {
	if err := r.client.Set(ctx, key, value, expiration).Err(); err != nil {
		return fmt.Errorf("failed to set key %s: %w", key, err)
	}
	return nil
}

// Delete removes a key from Redis
func (r *RedisClient) Delete(ctx context.Context, key string) error {
	return r.DeleteMultiple(ctx, key)
}

// DeleteMultiple removes multiple keys from Redis
func (r *RedisClient) DeleteMultiple(ctx context.Context, keys ...string) error {
	if len(keys) == 0 {
		return nil
	}
	if err := r.client.Del(ctx, keys...).Err(); err != nil {
		return fmt.Errorf("failed to delete keys: %w", err)
	}
	return nil
}

// Exists checks if a key exists in Redis
func (r *RedisClient) Exists(ctx context.Context, key string) (bool, error) {
	count, err := r.client.Exists(ctx, key).Result()
	if err != nil {
		return false, fmt.Errorf("failed to check existence of key %s: %w", key, err)
	}
	return count > 0, nil
}

// Expire sets expiration time for an existing key
func (r *RedisClient) Expire(ctx context.Context, key string, expiration time.Duration) error {
	if err := r.client.Expire(ctx, key, expiration).Err(); err != nil {
		return fmt.Errorf("failed to set expiration for key %s: %w", key, err)
	}
	return nil
}

// TTL returns the remaining time to live of a key
func (r *RedisClient) TTL(ctx context.Context, key string) (time.Duration, error) {
	ttl, err := r.client.TTL(ctx, key).Result()
	if err != nil {
		return 0, fmt.Errorf("failed to get TTL for key %s: %w", key, err)
	}
	return ttl, nil
}

// Increment increments the integer value of a key by 1
func (r *RedisClient) Increment(ctx context.Context, key string) (int64, error) {
	return r.IncrementBy(ctx, key, 1)
}

// IncrementBy increments the integer value of a key by the given amount
func (r *RedisClient) IncrementBy(ctx context.Context, key string, value int64) (int64, error) {
	result, err := r.client.IncrBy(ctx, key, value).Result()
	if err != nil {
		return 0, fmt.Errorf("failed to increment key %s: %w", key, err)
	}
	return result, nil
}

// Decrement decrements the integer value of a key by 1
func (r *RedisClient) Decrement(ctx context.Context, key string) (int64, error) {
	return r.DecrementBy(ctx, key, 1)
}

// DecrementBy decrements the integer value of a key by the given amount
func (r *RedisClient) DecrementBy(ctx context.Context, key string, value int64) (int64, error) {
	result, err := r.client.DecrBy(ctx, key, value).Result()
	if err != nil {
		return 0, fmt.Errorf("failed to decrement key %s: %w", key, err)
	}
	return result, nil
}

// GetSet atomically sets a key to a value and returns the old value
func (r *RedisClient) GetSet(ctx context.Context, key string, value string) (string, error) {
	oldVal, err := r.client.GetSet(ctx, key, value).Result()
	if err == redisclient.Nil {
		return "", nil // Key didn't exist, return empty string
	}
	if err != nil {
		return "", fmt.Errorf("failed to getset key %s: %w", key, err)
	}
	return oldVal, nil
}

// Ping checks the connection to Redis
func (r *RedisClient) Ping(ctx context.Context) error {
	if err := r.client.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("Redis ping failed: %w", err)
	}
	return nil
}

// Close closes the Redis connection
func (r *RedisClient) Close() error {
	return r.client.Close()
}

