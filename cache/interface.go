package cache

import (
	"context"
	"os"
	"time"

	l "github.com/RedHatInsights/sources-api-go/logger"
	redisClient "github.com/RedHatInsights/sources-api-go/redis"
	valkeyClient "github.com/RedHatInsights/sources-api-go/valkey"
	"github.com/go-redis/redis/v8"
)

// Client interface defines the unified cache operations
// This allows us to use either Redis or Valkey transparently
type Client interface {
	Ping(ctx context.Context) *redis.StatusCmd
	Set(ctx context.Context, key string, value interface{}, expiration time.Duration) *redis.StatusCmd
	Get(ctx context.Context, key string) *redis.StringCmd
	Del(ctx context.Context, keys ...string) *redis.IntCmd
	Exists(ctx context.Context, keys ...string) *redis.IntCmd
	Expire(ctx context.Context, key string, expiration time.Duration) *redis.BoolCmd
	TTL(ctx context.Context, key string) *redis.DurationCmd
	RPush(ctx context.Context, key string, values ...interface{}) *redis.IntCmd
	BLPop(ctx context.Context, timeout time.Duration, keys ...string) *redis.StringSliceCmd
	Close() error
}

// Nil constant for checking nil values from cache operations
const Nil = redis.Nil

var client Client

// Init initializes the cache client based on environment
// Uses Valkey if VALKEY_CACHE_HOST is set (production), otherwise Redis (development)
func Init(host string, port int, password string) error {
	// Check if we should use Valkey (production) or Redis (development)
	if os.Getenv("VALKEY_CACHE_HOST") != "" {
		l.Log.Infof("Initializing Valkey client for production environment at %s:%d", host, port)
		valkeyClient.Init()
		client = &valkeyClientWrapper{valkeyClient.Client}
	} else {
		l.Log.Infof("Initializing Redis client for development environment at %s:%d", host, port)
		redisClient.Init()
		client = &redisClientWrapper{redisClient.Client}
	}
	return nil
}

// GetClient returns the initialized cache client
func GetClient() Client {
	return client
}

// redisClientWrapper wraps the Redis client to implement the unified cache interface
type redisClientWrapper struct {
	*redis.Client
}

// valkeyClientWrapper wraps the Valkey client to implement the unified cache interface
type valkeyClientWrapper struct {
	*redis.Client
}
