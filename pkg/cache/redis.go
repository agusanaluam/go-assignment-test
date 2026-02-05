package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

var (
	Client   *redis.Client
	CacheTTL time.Duration
)

// Config holds Redis configuration
type Config struct {
	Host     string
	Port     string
	Password string
	DB       int
	TTL      time.Duration
}

// GetConfigFromEnv reads Redis configuration from environment variables
func GetConfigFromEnv() Config {
	ttlSeconds, _ := strconv.Atoi(getEnv("CACHE_TTL", "300"))
	db, _ := strconv.Atoi(getEnv("REDIS_DB", "0"))

	return Config{
		Host:     getEnv("REDIS_HOST", "localhost"),
		Port:     getEnv("REDIS_PORT", "6379"),
		Password: getEnv("REDIS_PASSWORD", ""),
		DB:       db,
		TTL:      time.Duration(ttlSeconds) * time.Second,
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// Initialize sets up the Redis connection
func Initialize(config Config) error {
	Client = redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", config.Host, config.Port),
		Password: config.Password,
		DB:       config.DB,
	})

	CacheTTL = config.TTL

	// Test connection with retry
	ctx := context.Background()
	maxRetries := 5
	var err error

	for i := 0; i < maxRetries; i++ {
		_, err = Client.Ping(ctx).Result()
		if err == nil {
			log.Println("Redis connection established")
			return nil
		}
		log.Printf("Failed to connect to Redis (attempt %d/%d): %v", i+1, maxRetries, err)
		time.Sleep(time.Duration(i+1) * 2 * time.Second)
	}

	// If Redis fails, we continue without caching
	log.Printf("Warning: Redis not available, caching disabled: %v", err)
	Client = nil
	return nil
}

// GetRedisClient returns the Redis client
func GetRedisClient() *redis.Client {
	return Client
}

// Set stores a value in Redis with the default TTL
func Set(ctx context.Context, key string, value interface{}) error {
	if Client == nil {
		return nil
	}

	data, err := json.Marshal(value)
	if err != nil {
		return err
	}

	return Client.Set(ctx, key, data, CacheTTL).Err()
}

// SetWithTTL stores a value in Redis with a custom TTL
func SetWithTTL(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	if Client == nil {
		return nil
	}

	data, err := json.Marshal(value)
	if err != nil {
		return err
	}

	return Client.Set(ctx, key, data, ttl).Err()
}

// Get retrieves a value from Redis
func Get(ctx context.Context, key string, dest interface{}) error {
	if Client == nil {
		return redis.Nil
	}

	data, err := Client.Get(ctx, key).Bytes()
	if err != nil {
		return err
	}

	return json.Unmarshal(data, dest)
}

// Delete removes a key from Redis
func Delete(ctx context.Context, key string) error {
	if Client == nil {
		return nil
	}

	return Client.Del(ctx, key).Err()
}

// DeletePattern removes all keys matching a pattern
func DeletePattern(ctx context.Context, pattern string) error {
	if Client == nil {
		return nil
	}

	iter := Client.Scan(ctx, 0, pattern, 0).Iterator()
	for iter.Next(ctx) {
		if err := Client.Del(ctx, iter.Val()).Err(); err != nil {
			return err
		}
	}
	return iter.Err()
}

// IsAvailable checks if Redis is connected
func IsAvailable() bool {
	return Client != nil
}
