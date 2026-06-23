package middleware

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/kg7825881/clerk-clone/internal/database"
)

// RequireAPIKey enforces programmatic B2B authorization boundaries on targeted endpoint matrices
func RequireAPIKey() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// 1. Extract the Authorization Header string
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Missing programmatic authorization token metadata parameters",
			})
		}

		// 2. Parse out the 'Bearer ' token signature string prefix split
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Malformed authorization format signature. Use 'Bearer clerk_env_xxxx'",
			})
		}

		plaintextKey := parts[1]

		// 3. Compute the SHA-256 hash digest of the incoming token string in real-time memory
		hashBytes := sha256.Sum256([]byte(plaintextKey))
		incomingHash := hex.EncodeToString(hashBytes[:])

		// 4. Query the relational database registry to look up an active matching token string mapping block
		var projectId, organizationId string
		var isActive bool

		query := `
			SELECT k.project_id, p.organization_id, k.is_active 
			FROM project_api_keys k
			JOIN projects p ON k.project_id = p.id
			WHERE k.key_hash = $1 AND (k.expires_at IS NULL OR k.expires_at > NOW())`

		ctx := c.UserContext()
		err := database.Pool.QueryRow(ctx, query, incomingHash).Scan(&projectId, &organizationId, &isActive)
		if err != nil || !isActive {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error": "Cryptographic token verification rejected or key context revoked permanently",
			})
		}

		// 🎯 ASYNC METRIC PASS: Non-blocking asynchronous update to track token usage metrics seamlessly
		go func(hashStr string) {
			bgCtx := context.Background()
			_, _ = database.Pool.Exec(bgCtx, `UPDATE project_api_keys SET last_used_at = NOW() WHERE key_hash = $1`, hashStr)
		}(incomingHash)

		// 5. Context Injection: Bind the resolved tenant IDs directly into the Fiber request context maps
		c.Locals("apiKeyProjectId", projectId)
		c.Locals("apiKeyOrganizationId", organizationId)

		return c.Next()
	}
}
