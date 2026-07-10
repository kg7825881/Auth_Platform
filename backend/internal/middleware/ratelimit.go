package middleware

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/kg7825881/clerk-clone/internal/database"
	"github.com/redis/go-redis/v9"
)

// GlobalRateLimiter applies a baseline limit to ALL routes to prevent DDoS
func GlobalRateLimiter() fiber.Handler {
	return limiter.New(limiter.Config{
		Max:        100,             // Max 100 requests per IP
		Expiration: 1 * time.Minute, // Per 1 minute
		KeyGenerator: func(c *fiber.Ctx) string {
			return "limiter:global:" + c.IP()
		},
		LimitReached: func(c *fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"error": "Rate limit exceeded. Please back off.",
				"code":  "GLOBAL_RATE_LIMIT_EXCEEDED",
			})
		},
		Storage: &redisStorage{client: database.RedisClient}, // 🎯 NOW USING REDIS
	})
}

// StrictRateLimiter applies a severe limit to sensitive endpoints (Login, Invites, MFA)
func StrictRateLimiter() fiber.Handler {
	return limiter.New(limiter.Config{
		Max:        5,               // Max 5 requests per IP
		Expiration: 1 * time.Minute, // Per 1 minute
		KeyGenerator: func(c *fiber.Ctx) string {
			return "limiter:strict:" + c.IP()
		},
		LimitReached: func(c *fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"error": "Too many sensitive actions attempted. Try again later.",
				"code":  "STRICT_RATE_LIMIT_EXCEEDED",
			})
		},
		Storage: &redisStorage{client: database.RedisClient}, // 🎯 NOW USING REDIS
	})
}

// ==========================================
// 🔌 REDIS ADAPTER FOR FIBER LIMITER
// ==========================================

// redisStorage implements Fiber's Storage interface using your global RedisClient
type redisStorage struct {
	client *redis.Client
}

func (s *redisStorage) Get(key string) ([]byte, error) {
	val, err := s.client.Get(context.Background(), key).Bytes()
	if err == redis.Nil {
		return nil, nil // Fiber expects nil, nil if the key doesn't exist
	}
	return val, err
}

func (s *redisStorage) Set(key string, val []byte, exp time.Duration) error {
	return s.client.Set(context.Background(), key, val, exp).Err()
}

func (s *redisStorage) Delete(key string) error {
	return s.client.Del(context.Background(), key).Err()
}

func (s *redisStorage) Reset() error {
	return s.client.FlushDB(context.Background()).Err()
}

func (s *redisStorage) Close() error {
	return nil // Handled globally by your app shutdown, not the limiter
}
