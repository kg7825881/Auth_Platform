package routes

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/kg7825881/clerk-clone/internal/database"
	"github.com/kg7825881/clerk-clone/internal/middleware"
	"github.com/kg7825881/clerk-clone/internal/services"
)

func generateSecureToken(length int) string {
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return fmt.Sprintf("fallback_token_%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(bytes)
}

func RegisterTenantRoutes(router fiber.Router) {
	// Secure all tenant administration routes via your authenticated JWT interceptor middleware
	tenant := router.Group("/workspaces", middleware.ProtectedRoute())

	// 1. Create Organization Workspace
	tenant.Post("/orgs", func(c *fiber.Ctx) error {
		ctx, cancel := context.WithTimeout(c.UserContext(), 5*time.Second)
		defer cancel()
		userId := c.Locals("userId").(string)

		var req struct {
			Name string `json:"name"`
			Slug string `json:"slug"`
		}
		if err := c.BodyParser(&req); err != nil || req.Name == "" || req.Slug == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Malformed organization setup variables"})
		}

		orgId := fmt.Sprintf("org_%d", time.Now().UnixNano())

		// Begin atomic database transaction block to guarantee registry and RBAC seat are written safely together
		tx, err := database.Pool.Begin(ctx)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to open transactional context"})
		}
		defer tx.Rollback(ctx)

		// Insert Organization Metadata Registry
		_, err = tx.Exec(ctx, `INSERT INTO organizations (id, name, slug, created_at, updated_at) VALUES ($1, $2, $3, NOW(), NOW())`, orgId, req.Name, req.Slug)
		if err != nil {
			fmt.Printf("❌ ORG INSERT FAILED: %v\n", err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Workspace collision anomaly or naming format violation", "details": err.Error()})
		}

		// Assign the creating user as the absolute workspace Owner seed role
		_, err = tx.Exec(ctx, `INSERT INTO organization_memberships (organization_id, user_id, role) VALUES ($1, $2, 'owner')`, orgId, userId)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to assign administrative seat permissions"})
		}

		_ = tx.Commit(ctx)
		return c.Status(fiber.StatusCreated).JSON(fiber.Map{"id": orgId, "name": req.Name, "slug": req.Slug})
	})

	// 2. Create Project inside Tenant Scope
	tenant.Post("/projects", middleware.RequireOrgRole("owner", "admin"), func(c *fiber.Ctx) error {
		ctx := c.UserContext()

		// 🎯 Extract the securely validated Organization ID directly from the middleware
		orgId := c.Locals("orgId").(string)

		var req struct {
			Name        string `json:"name"`
			Environment string `json:"environment"`
		}
		if err := c.BodyParser(&req); err != nil || req.Name == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Missing project descriptor parameters"})
		}

		if req.Environment == "" {
			req.Environment = "development"
		}

		projectId := fmt.Sprintf("proj_%d", time.Now().UnixNano())
		query := `INSERT INTO projects (id, organization_id, name, environment, created_at) VALUES ($1, $2, $3, $4, NOW())`

		_, err := database.Pool.Exec(ctx, query, projectId, orgId, req.Name, req.Environment)
		if err != nil {
			fmt.Printf("❌ PROJECT INSERT FAILED: %v\n", err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to append project container to database store", "details": err.Error()})
		}

		return c.Status(fiber.StatusCreated).JSON(fiber.Map{"id": projectId, "name": req.Name, "environment": req.Environment, "organization_id": orgId})
	})

	// 3. Issue Production/Development Cryptographic API Key Pair
	tenant.Post("/projects/:projectId/keys", func(c *fiber.Ctx) error {
		ctx := c.UserContext()
		projectId := c.Params("projectId")

		var req struct {
			Name string `json:"name"`
		}
		_ = c.BodyParser(&req)
		if req.Name == "" {
			req.Name = "Default Production Key"
		}

		// Resolve active environment profile to format prefix explicitly
		var env string
		err := database.Pool.QueryRow(ctx, "SELECT environment FROM projects WHERE id = $1", projectId).Scan(&env)
		if err != nil {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Target tracking environment context not resolved"})
		}

		// Execute cryptographic structural calculation sequence
		keyId, plaintextSecret, dbHash := services.GenerateAPIKey(env)

		query := `INSERT INTO project_api_keys (id, project_id, key_hash, name) VALUES ($1, $2, $3, $4)`
		_, err = database.Pool.Exec(ctx, query, keyId, projectId, dbHash, req.Name)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to secure and register computed token digests"})
		}

		// Return the plaintext token exactly ONCE back to the user interface canvas
		return c.Status(fiber.StatusCreated).JSON(fiber.Map{
			"key_id":        keyId,
			"name":          req.Name,
			"plaintext_key": plaintextSecret, // ⚠️ Crucial: Output plain token string exactly once
			"created_at":    time.Now(),
		})
	})

	// 4. Revoke / Rotate Live API Token Instantly
	tenant.Post("/keys/:keyId/revoke", func(c *fiber.Ctx) error {
		ctx := c.UserContext()
		keyId := c.Params("keyId")

		query := `UPDATE project_api_keys SET is_active = FALSE WHERE id = $1`
		_, err := database.Pool.Exec(ctx, query, keyId)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to deactivate key vector mapping parameters"})
		}

		return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": "API key revoked cleanly. Programmatic requests using this token will now be dropped."})
	})

	// ==========================================
	// 🔌 SECURE ENTERPRISE B2B RESOURCE GATEWAY
	// ==========================================

	// Create a dedicated sub-group protected exclusively by our new programmatic middleware
	v1ClientAPI := router.Group("/client-api")
	v1ClientAPI.Use(middleware.RequireAPIKey()) // 🎯 Enforces key verification blocks

	// Programmatic Resource Query: Fetch protected datasets scoped explicitly to the active tenant key container
	v1ClientAPI.Get("/customers", func(c *fiber.Ctx) error {
		// Retrieve the tenant identifiers injected by our validation middleware layer
		resolvedProjId := c.Locals("apiKeyProjectId").(string)
		resolvedOrgId := c.Locals("apiKeyOrganizationId").(string)

		// Mock Multi-Tenant Database Data Isolation Payload:
		// Real enterprise applications execute SELECT queries matching the resolved project ID constraint.
		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"status":  "Access Granted",
			"message": "Data isolation pipeline evaluated successfully.",
			"authorized_scope": fiber.Map{
				"organization_id": resolvedOrgId,
				"project_id":      resolvedProjId,
			},
			"tenant_datasets": []fiber.Map{
				{"id": "cust_1", "name": "Enterprise Client Alpha", "mrr_value": "$45,000"},
				{"id": "cust_2", "name": "SaaS Platform Beta", "mrr_value": "$12,500"},
			},
		})
	})

	// 5. List All Active API Keys for a Project
	tenant.Get("/projects/:projectId/keys", func(c *fiber.Ctx) error {
		ctx := c.UserContext()
		projectId := c.Params("projectId")

		query := `
			SELECT id, name, is_active, last_used_at, created_at 
			FROM project_api_keys 
			WHERE project_id = $1 AND is_active = TRUE
			ORDER BY created_at DESC`

		rows, err := database.Pool.Query(ctx, query, projectId)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch project key registry"})
		}
		defer rows.Close()

		var keys []fiber.Map
		for rows.Next() {
			var id, name string
			var isActive bool
			var lastUsedAt *time.Time
			var createdAt time.Time

			if err := rows.Scan(&id, &name, &isActive, &lastUsedAt, &createdAt); err == nil {
				var lastUsedStr string
				if lastUsedAt != nil {
					lastUsedStr = lastUsedAt.Format(time.RFC1123)
				} else {
					lastUsedStr = "Never Used"
				}

				keys = append(keys, fiber.Map{
					"id":           id,
					"name":         name,
					"is_active":    isActive,
					"last_used_at": lastUsedStr,
					"created_at":   createdAt.Format(time.RFC1123),
				})
			}
		}

		if keys == nil {
			keys = []fiber.Map{}
		}

		return c.Status(fiber.StatusOK).JSON(keys)
	})

	tenant.Get("/my-orgs", func(c *fiber.Ctx) error {
		ctx := c.UserContext()
		userId := c.Locals("userId").(string)

		query := `
			SELECT o.id, o.name, o.slug, om.role 
			FROM organizations o
			JOIN organization_memberships om ON o.id = om.organization_id
			WHERE om.user_id = $1
			ORDER BY o.name ASC`

		rows, err := database.Pool.Query(ctx, query, userId)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to query tenant registries"})
		}
		defer rows.Close()

		var orgs []fiber.Map
		for rows.Next() {
			var id, name, slug, role string
			if err := rows.Scan(&id, &name, &slug, &role); err == nil {
				orgs = append(orgs, fiber.Map{
					"id":   id,
					"name": name,
					"slug": slug,
					"role": role,
				})
			}
		}

		// Check what the current active cookie is so the frontend knows what to highlight
		activeOrgId := c.Cookies("active_org_context")

		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"organizations": orgs,
			"active_org_id": activeOrgId,
		})
	})

	// 🎯 2. Execute a Secure Workspace Context Switch
	tenant.Post("/switch", func(c *fiber.Ctx) error {
		ctx := c.UserContext()
		userId := c.Locals("userId").(string)

		var req struct {
			TargetOrgId string `json:"target_org_id"`
		}
		if err := c.BodyParser(&req); err != nil || req.TargetOrgId == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Missing target organization ID"})
		}

		// Verify the user actually belongs to this target organization before allowing the switch
		var role string
		err := database.Pool.QueryRow(ctx, `SELECT role FROM organization_memberships WHERE user_id = $1 AND organization_id = $2`, userId, req.TargetOrgId).Scan(&role)

		if err != nil {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "Unauthorized tenant crossover attempt blocked"})
		}

		// Security Check Passed! Drop the context cookie into their browser
		c.Cookie(&fiber.Cookie{
			Name:     "active_org_context",
			Value:    req.TargetOrgId,
			Expires:  time.Now().Add(time.Hour * 24 * 7),
			HTTPOnly: true,  // Keep it secure from XSS
			Secure:   false, // Set to true in production with HTTPS
			SameSite: "Lax",
			Path:     "/",
		})

		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"message":       "Workspace context switched successfully",
			"active_org_id": req.TargetOrgId,
			"role":          role,
		})
	})

	// 🧪 TEMPORARY RBAC TEST ENDPOINT
	// We are protecting this route so ONLY "owner" roles can access it.
	tenant.Get("/rbac-test", middleware.RequireOrgRole("owner"), func(c *fiber.Ctx) error {
		// If the middleware lets them through, it will inject these variables!
		orgId := c.Locals("orgId").(string)
		orgRole := c.Locals("orgRole").(string)

		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"message":            "RBAC Verification Passed! You have access to this highly sensitive resource.",
			"active_workspace":   orgId,
			"your_verified_role": orgRole,
		})
	})

	// ==========================================
	// 🤝 B2B TEAM INVITATION ENGINE
	// ==========================================

	// 1. Fetch Pending Invitations (Requires Admin/Owner Role)
	tenant.Get("/invites", middleware.RequireOrgRole("owner", "admin"), func(c *fiber.Ctx) error {
		ctx := c.UserContext()
		orgId := c.Locals("orgId").(string)

		query := `SELECT id, email, role, token, expires_at, created_at FROM organization_invitations WHERE organization_id = $1 ORDER BY created_at DESC`
		rows, err := database.Pool.Query(ctx, query, orgId)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch pending invitations"})
		}
		defer rows.Close()

		var invites []fiber.Map
		for rows.Next() {
			var id, email, role, token string
			var expiresAt, createdAt time.Time
			if err := rows.Scan(&id, &email, &role, &token, &expiresAt, &createdAt); err == nil {
				invites = append(invites, fiber.Map{
					"id":         id,
					"email":      email,
					"role":       role,
					"token":      token,
					"expires_at": expiresAt.Format(time.RFC1123),
					"status":     "Pending",
				})
			}
		}

		if invites == nil {
			invites = []fiber.Map{}
		}
		return c.Status(fiber.StatusOK).JSON(invites)
	})

	// 2. Generate Cryptographic Invite Token (Requires Admin/Owner Role)
	tenant.Post("/invites", middleware.StrictRateLimiter(), middleware.RequireOrgRole("owner", "admin"), func(c *fiber.Ctx) error {
		ctx := c.UserContext()
		orgId := c.Locals("orgId").(string)

		var req struct {
			Email string `json:"email"`
			Role  string `json:"role"`
		}
		if err := c.BodyParser(&req); err != nil || req.Email == "" || req.Role == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Missing email or role parameters"})
		}

		inviteId := fmt.Sprintf("inv_%d", time.Now().UnixNano())
		token := generateSecureToken(32)                // 64-character hex string
		expiresAt := time.Now().Add(7 * 24 * time.Hour) // 7 Day Expiration

		query := `INSERT INTO organization_invitations (id, organization_id, email, role, token, expires_at) VALUES ($1, $2, $3, $4, $5, $6)`
		_, err := database.Pool.Exec(ctx, query, inviteId, orgId, req.Email, req.Role, token, expiresAt)

		if err != nil {
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": "User already has a pending invitation to this workspace."})
		}

		// In a production app, we would trigger an email via SendGrid/AWS SES here.
		// For now, we return the token directly so we can test it on the dashboard.
		return c.Status(fiber.StatusCreated).JSON(fiber.Map{
			"message":     "Invitation generated securely",
			"invite_link": fmt.Sprintf("http://localhost:3000/accept-invite?token=%s", token),
			"raw_token":   token,
		})
	})

	// 3. Consume/Accept Invitation Token (Requires generic User Auth, NO specific Org Context)
	// Notice we use the base router here, NOT the `tenant` group, because the user isn't in the org yet!
	// In backend/internal/routes/tenant.go
	router.Post("/workspaces/invites/accept", middleware.ProtectedRoute(), func(c *fiber.Ctx) error {
		ctx, cancel := context.WithTimeout(c.UserContext(), 5*time.Second)
		defer cancel()

		userId := c.Locals("userId").(string)

		var req struct {
			Token string `json:"token"`
		}
		if err := c.BodyParser(&req); err != nil || req.Token == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Missing invitation token"})
		}

		// Begin atomic execution layer to prevent race conditions
		tx, err := database.Pool.Begin(ctx)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to initialize secure transaction context"})
		}
		defer tx.Rollback(ctx)

		var orgId, role string
		var expiresAt time.Time

		// Check token existence and expiration tracking window
		query := `SELECT organization_id, role, expires_at FROM organization_invitations WHERE token = $1`
		err = tx.QueryRow(ctx, query, req.Token).Scan(&orgId, &role, &expiresAt)
		if err != nil {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Invalid or expired workspace signature token"})
		}

		if time.Now().After(expiresAt) {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "This invitation link has expired"})
		}

		// Bind user to organization with conflict safety
		_, err = tx.Exec(ctx, `
            INSERT INTO organization_memberships (organization_id, user_id, role) 
            VALUES ($1, $2, $3) 
            ON CONFLICT (organization_id, user_id) DO NOTHING`, orgId, userId, role)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to secure organizational identity binding"})
		}

		// Burn token to enforce single-use integrity
		_, err = tx.Exec(ctx, `DELETE FROM organization_invitations WHERE token = $1`, req.Token)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to burn token sequence context"})
		}

		if err := tx.Commit(ctx); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Transaction commit exception encountered"})
		}

		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"message":      "Welcome to the team! Workspace access granted.",
			"redirect_org": orgId,
		})
	})
}
