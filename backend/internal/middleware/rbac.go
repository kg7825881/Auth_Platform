package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/kg7825881/clerk-clone/internal/database"
)

// RequireOrgRole intercepts requests, reads the active workspace cookie,
// and validates the user's role against the permitted roles for that endpoint.
func RequireOrgRole(allowedRoles ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := c.Context()
		userId := c.Locals("userId").(string)

		// 1. Extract the active tenant context from the browser cookies
		orgId := c.Cookies("active_org_context")
		if orgId == "" {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error": "No active workspace context selected. Please select an organization.",
			})
		}

		// 2. Query PostgreSQL to verify the user is actually a member of this org
		// and retrieve their specific role authorization tag.
		var role string
		query := `SELECT role FROM organization_memberships WHERE user_id = $1 AND organization_id = $2`
		err := database.Pool.QueryRow(ctx, query, userId, orgId).Scan(&role)

		if err != nil {
			// If no row is found, they are either not a member, or the org was deleted
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error": "Workspace membership invalid or revoked.",
			})
		}

		// 3. RBAC Check: Does their role match any of the allowed roles for this route?
		hasAccess := false
		for _, allowed := range allowedRoles {
			if role == allowed {
				hasAccess = true
				break
			}
		}

		if !hasAccess {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error": "RBAC Guard: Your current workspace role (" + role + ") lacks permission for this action.",
			})
		}

		// 4. Verification Passed: Inject the org ID and Role into local context
		// so the final route handler can use them without querying the DB again!
		c.Locals("orgId", orgId)
		c.Locals("orgRole", role)

		return c.Next()
	}
}
