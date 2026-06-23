package database

import (
	"context"
	"log"
	"time"

	"github.com/kg7825881/clerk-clone/internal/config"
	"github.com/redis/go-redis/v9"
)

// RedisClient is the global shared connection pool handle
var RedisClient *redis.Client

// ConnectRedis initializes the connection pool to the caching layer
func ConnectRedis() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Assuming REDIS_URL is defined in your config envs (e.g., "localhost:6379")
	addr := "localhost:6379"
	if config.Envs.RedisURL != "" {
		addr = config.Envs.RedisURL
	}

	RedisClient = redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: "", // No password set in standard local dev
		DB:       0,  // Default DB allocation slot
	})

	// Verify the connection loop via a Ping command check
	_, err := RedisClient.Ping(ctx).Result()
	if err != nil {
		log.Fatalf("❌ FATAL: Failed to establish connection to Redis cluster: %v", err)
	}

	log.Println("⚡ Redis cache cluster integrated cleanly [Sub-millisecond validation active]")
}
