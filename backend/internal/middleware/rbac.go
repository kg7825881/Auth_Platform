package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/kg7825881/clerk-clone/internal/database"
)

// RequireRole checks if the authenticated user has the necessary role
func RequireRole(requiredRole string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userId := c.Locals("userId").(string)

		var userRole string
		err := database.Pool.QueryRow(c.UserContext(), "SELECT role FROM users WHERE id = $1", userId).Scan(&userRole)

		if err != nil || userRole != requiredRole {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error": "Access denied: insufficient permissions",
			})
		}

		return c.Next()
	}
}

// RequireOrgRole checks for roles within a specific organization context
func RequireOrgRole(allowedRoles ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// 1. Get the orgId from the session/context
		orgId := c.Cookies("active_org_context")
		if orgId == "" {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "No active workspace context"})
		}

		// 2. Query the database to check the user's role in this specific org
		userId := c.Locals("userId").(string)
		var role string
		err := database.Pool.QueryRow(c.UserContext(),
			"SELECT role FROM organization_memberships WHERE user_id = $1 AND organization_id = $2",
			userId, orgId).Scan(&role)

		if err != nil {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "Access denied to this workspace"})
		}

		// 3. Check if the user's role is in the allowed list
		isAllowed := false
		for _, r := range allowedRoles {
			if role == r {
				isAllowed = true
				break
			}
		}

		if !isAllowed {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "Insufficient workspace permissions"})
		}

		// 4. Inject into context for later use
		c.Locals("orgId", orgId)
		c.Locals("orgRole", role)

		return c.Next()
	}
}
