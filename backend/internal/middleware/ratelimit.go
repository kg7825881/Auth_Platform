package middleware

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
)

// GlobalRateLimiter applies a baseline limit to ALL routes to prevent DDoS
func GlobalRateLimiter() fiber.Handler {
	return limiter.New(limiter.Config{
		Max:        100,             // Max 100 requests per IP
		Expiration: 1 * time.Minute, // Per 1 minute
		KeyGenerator: func(c *fiber.Ctx) string {
			return c.IP() // Track requests by IP address
		},
		LimitReached: func(c *fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"error": "Rate limit exceeded. Please back off.",
				"code":  "GLOBAL_RATE_LIMIT_EXCEEDED",
			})
		},
	})
}

// StrictRateLimiter applies a severe limit to sensitive endpoints (Login, Invites, MFA)
func StrictRateLimiter() fiber.Handler {
	return limiter.New(limiter.Config{
		Max:        5,               // Max 5 requests per IP
		Expiration: 1 * time.Minute, // Per 1 minute
		KeyGenerator: func(c *fiber.Ctx) string {
			return c.IP()
		},
		LimitReached: func(c *fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"error": "Too many sensitive actions attempted. Try again later.",
				"code":  "STRICT_RATE_LIMIT_EXCEEDED",
			})
		},
	})
}
