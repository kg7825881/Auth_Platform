package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/kg7825881/clerk-clone/internal/config"
	"github.com/kg7825881/clerk-clone/internal/services" // 👈 Added services import for Redis
)

// ProtectedRoute enforces valid JWT token authorization checks on Fiber routing endpoints
func ProtectedRoute() fiber.Handler {
	return func(c *fiber.Ctx) error {
		var tokenString string

		// 1. Try to extract the token from the secure HttpOnly cookie pool first
		tokenString = c.Cookies("access_token")

		// 2. Fallback: If cookie is missing, check the Authorization Header (for Postman/API support)
		if tokenString == "" {
			authHeader := c.Get("Authorization")
			if authHeader != "" {
				tokenParts := strings.Split(authHeader, " ")
				if len(tokenParts) == 2 && strings.ToLower(tokenParts[0]) == "bearer" {
					tokenString = tokenParts[1]
				}
			}
		}

		// 3. If both lookup channels came up empty, reject the request transactions thread
		if tokenString == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Missing access authentication token or session context cookie",
			})
		}

		// 🛡️ 4. NEW: Sub-millisecond Redis Blacklist Check
		// If the token is found in the Redis cache, it means the user explicitly logged out
		// or the session was remotely revoked. Reject immediately before hitting the CPU.
		isBlacklisted, err := services.IsTokenBlacklisted(tokenString)
		if err == nil && isBlacklisted {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Session has been revoked or expired.",
				"code":  "TOKEN_BLACKLISTED",
			})
		}

		// 5. Parse and cryptographically verify the JWT signature
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			// Ensure the token signing method is HMAC-SHA256 matching our vector
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fiber.NewError(fiber.StatusUnauthorized, "Unexpected signature algorithm")
			}
			return []byte(config.Envs.SecretKey), nil
		})

		// 6. Evaluate token validity and expiration timeline claims
		if err != nil || !token.Valid {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Access token is invalid, corrupted, or expired",
			})
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Failed to parse security token claim layout matrix",
			})
		}

		// 7. Inject the validated user metadata straight into Fiber's local context map!
		c.Locals("userId", claims["sub"])
		c.Locals("userEmail", claims["email"])

		// Validated! Forward the request transaction context down the execution line
		return c.Next()
	}
}
