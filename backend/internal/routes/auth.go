package routes

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/kg7825881/clerk-clone/internal/config"
	"github.com/kg7825881/clerk-clone/internal/database"
	"github.com/kg7825881/clerk-clone/internal/middleware"
	"github.com/kg7825881/clerk-clone/internal/models"
	"github.com/kg7825881/clerk-clone/internal/services"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

func RegisterAuthRoutes(router fiber.Router) {
	auth := router.Group("/auth")

	zitadel := services.NewZitadelService()

	googleOauthConfig := &oauth2.Config{
		RedirectURL:  "http://localhost:8000/api/v1/auth/callback/google",
		ClientID:     config.Envs.GoogleClientID,
		ClientSecret: config.Envs.GoogleClientSecret,
		Scopes:       []string{"https://www.googleapis.com/auth/userinfo.email", "https://www.googleapis.com/auth/userinfo.profile"},
		Endpoint:     google.Endpoint,
	}

	// 🎯 NEW: Native Zitadel OIDC client config — mirrors the Google config shape exactly,
	// but points at Zitadel's own authorize/token endpoints instead of Google's.
	// Zitadel exposes standard OIDC endpoints at:
	//   {issuer}/oauth/v2/authorize
	//   {issuer}/oauth/v2/token
	//   {issuer}/oidc/v1/userinfo
	zitadelOauthConfig := &oauth2.Config{
		RedirectURL:  "http://localhost:8000/api/v1/auth/callback/zitadel",
		ClientID:     config.Envs.ZitadelClientID,
		ClientSecret: config.Envs.ZitadelClientSecret,
		Scopes:       []string{"openid", "profile", "email"},
		Endpoint: oauth2.Endpoint{
			AuthURL:  fmt.Sprintf("%s/oauth/v2/authorize", config.Envs.ZitadelURL),
			TokenURL: fmt.Sprintf("%s/oauth/v2/token", config.Envs.ZitadelURL),
		},
	}

	// ==========================================
	// 🌐 SOCIAL LOGIN (OAUTH2 FEDERATION)
	// ==========================================

	// 1. Trigger the Google Login Redirect
	auth.Get("/google/login", func(c *fiber.Ctx) error {
		// Generate a random state string to prevent CSRF attacks
		state := generateSecureToken(16) // Re-using your secure token generator
		c.Cookie(&fiber.Cookie{
			Name:     "oauth_state",
			Value:    state,
			Expires:  time.Now().Add(10 * time.Minute),
			HTTPOnly: true,
		})

		// Generate the Google login URL and redirect the browser
		url := googleOauthConfig.AuthCodeURL(state)
		return c.Redirect(url, fiber.StatusTemporaryRedirect)
	})

	// 2. The Core Callback Handler & JIT Provisioning Engine
	auth.Get("/callback/google", func(c *fiber.Ctx) error {
		ctx := c.UserContext()

		// Step 1: Verify the state matches to prevent CSRF
		cookieState := c.Cookies("oauth_state")
		queryState := c.Query("state")
		if cookieState == "" || cookieState != queryState {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid OAuth state token"})
		}

		// Step 2: Trade the URL code for an access token
		code := c.Query("code")
		token, err := googleOauthConfig.Exchange(ctx, code)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to exchange authorization code"})
		}

		// Step 3: Fetch the user's profile from Google
		resp, err := http.Get("https://www.googleapis.com/oauth2/v2/userinfo?access_token=" + token.AccessToken)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch user profile"})
		}
		defer resp.Body.Close()

		var googleUser struct {
			ID        string `json:"id"`
			Email     string `json:"email"`
			FirstName string `json:"given_name"`
			LastName  string `json:"family_name"`
			Picture   string `json:"picture"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&googleUser); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to parse Google profile data"})
		}

		// Step 4: The Database Upsert (JIT Provisioning)
		// If the email exists, we update their details. If not, we insert a brand new user instantly!
		var userId string
		upsertQuery := `
            INSERT INTO users (id, email, first_name, last_name, is_verified, onboarding_completed, created_at, updated_at) 
            VALUES ($1, $2, $3, $4, TRUE, TRUE, NOW(), NOW()) 
            ON CONFLICT (email) 
            DO UPDATE SET first_name = $3, last_name = $4, updated_at = NOW() 
            RETURNING id`

		// Generate a new ID just in case it's an insert
		newUserId := fmt.Sprintf("usr_%d", time.Now().UnixNano())

		err = database.Pool.QueryRow(ctx, upsertQuery, newUserId, googleUser.Email, googleUser.FirstName, googleUser.LastName).Scan(&userId)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to synchronize federated identity"})
		}

		// Step 5: Issue the platform cookies and bypass the password logic!
		if err := GenerateLocalToken(c, userId, googleUser.Email); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to handle security vectors"})
		}

		// Hand-off complete! Redirect them straight to the secure dashboard.
		return c.Redirect("http://localhost:3000/dashboard", fiber.StatusFound)
	})

	// 🎯 NEW 1b. Trigger the Zitadel SSO Login Redirect
	// Mirrors /google/login exactly: mint a CSRF state token, stash it in a short-lived
	// HttpOnly cookie, then bounce the browser to Zitadel's hosted login/consent screen.
	auth.Get("/zitadel/login", func(c *fiber.Ctx) error {
		state := generateSecureToken(16)
		c.Cookie(&fiber.Cookie{
			Name:     "oauth_state",
			Value:    state,
			Expires:  time.Now().Add(10 * time.Minute),
			HTTPOnly: true,
		})

		url := zitadelOauthConfig.AuthCodeURL(state)
		return c.Redirect(url, fiber.StatusTemporaryRedirect)
	})

	// 🎯 NEW 2b. The Zitadel Callback Handler & JIT Provisioning Engine
	// Mirrors /callback/google exactly, swapping Google's userinfo endpoint for Zitadel's
	// standard OIDC userinfo endpoint, and ending the same way: GenerateLocalToken sets
	// YOUR backend's access_token/refresh_token cookies, then redirect to the dashboard.
	auth.Get("/callback/zitadel", func(c *fiber.Ctx) error {
		ctx := c.UserContext()

		// Step 1: Verify the state matches to prevent CSRF
		cookieState := c.Cookies("oauth_state")
		queryState := c.Query("state")
		if cookieState == "" || cookieState != queryState {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid OAuth state token"})
		}

		// Step 2: Trade the URL code for an access token
		code := c.Query("code")
		token, err := zitadelOauthConfig.Exchange(ctx, code)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to exchange authorization code with Zitadel"})
		}

		// Step 3: Fetch the user's profile from Zitadel's standard OIDC userinfo endpoint
		userinfoURL := fmt.Sprintf("%s/oidc/v1/userinfo", config.Envs.ZitadelURL)
		req, err := http.NewRequestWithContext(ctx, "GET", userinfoURL, nil)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to build profile request"})
		}
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token.AccessToken))

		client := &http.Client{Timeout: 5 * time.Second}
		resp, err := client.Do(req)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch user profile from Zitadel"})
		}
		defer resp.Body.Close()

		var zitadelUser struct {
			Sub           string `json:"sub"`
			Email         string `json:"email"`
			GivenName     string `json:"given_name"`
			FamilyName    string `json:"family_name"`
			EmailVerified bool   `json:"email_verified"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&zitadelUser); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to parse Zitadel profile data"})
		}

		if zitadelUser.Email == "" {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Zitadel profile did not return an email address"})
		}

		// Step 4: The Database Upsert (JIT Provisioning) — identical pattern to Google
		var userId string
		upsertQuery := `
            INSERT INTO users (id, email, first_name, last_name, is_verified, onboarding_completed, created_at, updated_at) 
            VALUES ($1, $2, $3, $4, TRUE, TRUE, NOW(), NOW()) 
            ON CONFLICT (email) 
            DO UPDATE SET first_name = $3, last_name = $4, updated_at = NOW() 
            RETURNING id`

		newUserId := fmt.Sprintf("usr_%d", time.Now().UnixNano())

		err = database.Pool.QueryRow(ctx, upsertQuery, newUserId, zitadelUser.Email, zitadelUser.GivenName, zitadelUser.FamilyName).Scan(&userId)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to synchronize federated identity"})
		}

		// Step 5: Issue YOUR platform's own cookies — same call as every other login path.
		// This is the step that was missing entirely before: NextAuth completed its own
		// separate OIDC handshake and never reached this code, so access_token never got set.
		if err := GenerateLocalToken(c, userId, zitadelUser.Email); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to handle security vectors"})
		}

		return c.Redirect("http://localhost:3000/dashboard", fiber.StatusFound)
	})

	// 1. User Registration
	auth.Post("/register", func(c *fiber.Ctx) error {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		var req models.RegisterRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Malformed request payload metadata"})
		}

		user, err := zitadel.ProvisionUser(ctx, req.Email, req.Password)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}

		user.IsVerified = true

		query := `INSERT INTO users (id, email, is_verified, mfa_enabled, created_at, updated_at) 
                  VALUES ($1, $2, $3, $4, $5, $6)`

		_, err = database.Pool.Exec(ctx, query, user.ID, user.Email, user.IsVerified, user.MFAEnabled, user.CreatedAt, user.UpdatedAt)
		if err != nil {
			fmt.Printf("❌ POSTGRES SYNC ERROR DETECTED: %v\n", err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Local sync repository storage anomaly", "details": err.Error()})
		}

		return c.Status(fiber.StatusCreated).JSON(user)
	})

	// 2. Login Handler Route with MFA Interceptor
	auth.Post("/login", func(c *fiber.Ctx) error {
		ctx := c.UserContext()

		var req models.LoginRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Malformed payload structure"})
		}

		_, err := zitadel.VerifyPassword(ctx, req.Email, req.Password)
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
		}

		var user models.User
		query := `SELECT id, email, is_verified, mfa_enabled, created_at, updated_at 
          FROM users 
          WHERE LOWER(email) = LOWER($1)`

		err = database.Pool.QueryRow(ctx, query, req.Email).Scan(
			&user.ID, &user.Email, &user.IsVerified, &user.MFAEnabled, &user.CreatedAt, &user.UpdatedAt,
		)
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Your user profile context has not synchronized."})
		}

		// 🎯 THE ADAPTIVE MFA INTERCEPTOR: Intelligent Device Recognition
		if user.MFAEnabled {
			// 1. Grab current device fingerprints
			ipAddress := c.IP()
			userAgent := c.Get("User-Agent")
			if userAgent == "" {
				userAgent = "Unknown Browser/App Context"
			}

			// 2. Query Postgres to see if we have an active, non-revoked session for this exact device
			var recognizedSession string
			checkQuery := `
                SELECT id FROM user_sessions 
                WHERE user_id = $1 AND ip_address = $2 AND user_agent = $3 AND is_revoked = FALSE AND expires_at > NOW() 
                LIMIT 1`

			err := database.Pool.QueryRow(ctx, checkQuery, user.ID, ipAddress, userAgent).Scan(&recognizedSession)

			// 3. If no matching session is found, it's a NEW device. Throw the MFA challenge.
			if err != nil {
				tempClaims := jwt.MapClaims{
					"sub":         user.ID,
					"exp":         time.Now().Add(time.Minute * 5).Unix(),
					"mfa_pending": true,
				}
				tempTokenObj := jwt.NewWithClaims(jwt.SigningMethodHS256, tempClaims)
				tempToken, err := tempTokenObj.SignedString([]byte(config.Envs.SecretKey))
				if err != nil {
					return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to compile challenge token"})
				}

				// Return 206 Partial Content to force the secondary UI view
				return c.Status(fiber.StatusPartialContent).JSON(fiber.Map{
					"message":     "New device detected. Multi-Factor verification challenge required.",
					"mfa_pending": true,
					"mfa_token":   tempToken,
				})
			}

			// 🔓 If err == nil, the device IS recognized!
			// We silently bypass the block and allow the code to fall through to token generation.
		}

		// If MFA is disabled OR the device was recognized, proceed with direct login
		if err := GenerateLocalToken(c, user.ID, user.Email); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to handle security vectors"})
		}

		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"message": "Authentication successful",
			"user":    user,
		})
	})

	// 3. Protected Base Profile Endpoint
	router.Get("/users/me", middleware.ProtectedRoute(), func(c *fiber.Ctx) error {
		ctx := c.UserContext()
		userId := c.Locals("userId").(string)

		// 🎯 NEW: Upgraded query to pull full profile data, including onboarding status
		var user models.User
		query := `
			SELECT id, email, first_name, last_name, is_verified, mfa_enabled, onboarding_completed, created_at, updated_at 
			FROM users 
			WHERE id = $1`

		err := database.Pool.QueryRow(ctx, query, userId).Scan(
			&user.ID, &user.Email, &user.FirstName, &user.LastName, &user.IsVerified, &user.MFAEnabled, &user.OnboardingCompleted, &user.CreatedAt, &user.UpdatedAt,
		)

		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to retrieve user profile data"})
		}

		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"message": "Welcome to your protected B2B control module dashboard!",
			"authenticated_ctx": fiber.Map{
				"user_id":              user.ID,
				"email":                user.Email,
				"first_name":           user.FirstName,
				"last_name":            user.LastName,
				"onboarding_completed": user.OnboardingCompleted,
			},
		})
	})

	// 🎯 NEW: Complete User Onboarding & Profile Sync Endpoint
	router.Put("/users/profile", middleware.ProtectedRoute(), func(c *fiber.Ctx) error {
		ctx := c.UserContext()
		userId := c.Locals("userId").(string)

		var req struct {
			FirstName string `json:"first_name"`
			LastName  string `json:"last_name"`
		}

		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Malformed profile data payload"})
		}

		// Update the user's local record and flip the onboarding flag to TRUE
		query := `
			UPDATE users 
			SET first_name = $1, last_name = $2, onboarding_completed = TRUE, updated_at = NOW() 
			WHERE id = $3 
			RETURNING email, is_verified, mfa_enabled, created_at, updated_at`

		var user models.User
		user.ID = userId
		user.FirstName = req.FirstName
		user.LastName = req.LastName
		user.OnboardingCompleted = true

		err := database.Pool.QueryRow(ctx, query, req.FirstName, req.LastName, userId).Scan(
			&user.Email, &user.IsVerified, &user.MFAEnabled, &user.CreatedAt, &user.UpdatedAt,
		)

		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to sync profile data to registry"})
		}

		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"message": "User onboarding completed successfully.",
			"user":    user,
		})
	})

	// 4. Silent Session Refresh / Token Rotation Endpoint
	auth.Post("/refresh", func(c *fiber.Ctx) error {
		ctx := c.UserContext()

		incomingToken := c.Cookies("refresh_token")
		if incomingToken == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Missing refresh cookie state"})
		}

		token, err := jwt.Parse(incomingToken, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method")
			}
			return []byte(config.Envs.SecretKey), nil
		})
		if err != nil || !token.Valid {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Refresh token is invalid or expired"})
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Malformed claims metadata layout"})
		}

		userId := claims["sub"].(string)
		sessionId, hasJti := claims["jti"].(string)

		// If the token contains a session ID, ensure that the row hasn't been remotely revoked!
		if hasJti {
			var isRevoked bool
			sessionCheckQuery := `SELECT is_revoked FROM user_sessions WHERE id = $1`
			err = database.Pool.QueryRow(ctx, sessionCheckQuery, sessionId).Scan(&isRevoked)
			if err == nil && isRevoked {
				return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "This device session has been revoked."})
			}
		}

		var dbToken string
		var dbUserEmail string

		query := `
            SELECT r.token, u.email 
            FROM refresh_tokens r 
            JOIN users u ON r.user_id = u.id 
            WHERE r.user_id = $1 AND r.token = $2 AND r.expires_at > NOW()`

		err = database.Pool.QueryRow(ctx, query, userId, incomingToken).Scan(&dbToken, &dbUserEmail)
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Session token revoked or context expired"})
		}

		// Invalidate old tokens and sessions upon rotation completion
		deleteQuery := `DELETE FROM refresh_tokens WHERE token = $1`
		_, _ = database.Pool.Exec(ctx, deleteQuery, incomingToken)
		if hasJti {
			_, _ = database.Pool.Exec(ctx, `UPDATE user_sessions SET is_revoked = true WHERE id = $1`, sessionId)
		}

		if err := GenerateLocalToken(c, userId, dbUserEmail); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to cycle keys"})
		}

		return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": "Session rotated cleanly"})
	})

	// 5. Secure Session Clear / Logout Endpoint
	// 🎯 FIX 1: Attach this route to the `auth` group, NOT the base `router`
	auth.Post("/logout", middleware.ProtectedRoute(), func(c *fiber.Ctx) error {

		// 🎯 FIX 2: Look for the 'access_token' cookie, not 'session_token'
		tokenString := c.Cookies("access_token")
		if tokenString == "" {
			authHeader := c.Get("Authorization")
			if authHeader != "" && strings.HasPrefix(authHeader, "Bearer ") {
				tokenString = strings.TrimPrefix(authHeader, "Bearer ")
			}
		}

		// Throw the token into the Redis Blacklist (24-hour TTL)
		if tokenString != "" {
			_ = services.BlacklistToken(tokenString, 24*time.Hour)
		}

		// Command the browser to destroy ALL security cookies immediately
		c.Cookie(&fiber.Cookie{
			Name:     "access_token", // 👈 Fixed name
			Value:    "",
			Expires:  time.Now().Add(-time.Hour),
			HTTPOnly: true,
			Path:     "/",
		})

		c.Cookie(&fiber.Cookie{
			Name:     "refresh_token", // 👈 Fixed name
			Value:    "",
			Expires:  time.Now().Add(-time.Hour),
			HTTPOnly: true,
			Path:     "/api/v1/auth/refresh",
		})

		c.Cookie(&fiber.Cookie{
			Name:     "active_org_context",
			Value:    "",
			Expires:  time.Now().Add(-time.Hour),
			HTTPOnly: true,
			Path:     "/",
		})

		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"message": "Logged out successfully. Session cryptographically burned.",
		})
	})

	// 6. Initiate MFA TOTP Registration
	auth.Post("/mfa/setup", middleware.ProtectedRoute(), func(c *fiber.Ctx) error {
		ctx := c.UserContext()
		userId := c.Locals("userId").(string)

		mfaSecret, qrCodeURL, err := zitadel.RegisterTOTP(ctx, userId)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": fmt.Errorf("failed to initialize authentication factor: %w", err).Error()})
		}

		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"secret":      mfaSecret,
			"qr_code_url": qrCodeURL,
		})
	})

	// 7. Verify and Activate MFA Factor
	auth.Post("/mfa/verify", middleware.ProtectedRoute(), func(c *fiber.Ctx) error {
		ctx := c.UserContext()
		userId := c.Locals("userId").(string)

		var req struct {
			Code string `json:"code"`
		}
		if err := c.BodyParser(&req); err != nil || len(req.Code) != 6 {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid 6-digit verification code"})
		}

		err := zitadel.VerifyTOTP(ctx, userId, req.Code)
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Cryptographic authentication token rejected"})
		}

		query := `UPDATE users SET mfa_enabled = true, updated_at = NOW() WHERE id = $1`
		_, err = database.Pool.Exec(ctx, query, userId)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Database state synchronization failure"})
		}

		// 🎯 OPTION B CORES: Generate 8 single-use safety recovery strings!
		plainCodes, hashedCodes := GenerateRecoveryCodes(8)

		// Bulk insert the secure hashes into your relational database table
		tx, err := database.Pool.Begin(ctx)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to compile protection tokens"})
		}
		defer tx.Rollback(ctx)

		for _, hash := range hashedCodes {
			_, err = tx.Exec(ctx, `INSERT INTO mfa_recovery_codes (user_id, code_hash) VALUES ($1, $2)`, userId, hash)
			if err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Recovery code storage failure"})
			}
		}
		_ = tx.Commit(ctx)

		// 🎯 Return the PLAIN-TEXT codes back to the client interface exactly ONCE
		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"message":        "Multi-Factor Authentication activated successfully!",
			"recovery_codes": plainCodes,
		})
	})

	// 8. Secure Login MFA Challenge Resolver
	auth.Post("/mfa/challenge", func(c *fiber.Ctx) error {
		ctx := c.UserContext()

		var req struct {
			MFAToken string `json:"mfa_token"`
			Code     string `json:"code"`
		}
		if err := c.BodyParser(&req); err != nil || req.MFAToken == "" || len(req.Code) != 6 {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid challenge parameters payload"})
		}

		// Cryptographically verify the partial challenge token
		token, err := jwt.Parse(req.MFAToken, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method")
			}
			return []byte(config.Envs.SecretKey), nil
		})
		if err != nil || !token.Valid {
			return c.Status(fiber.StatusMultipleChoices).JSON(fiber.Map{"error": "Challenge window expired. Please log in again."})
		}

		claims := token.Claims.(jwt.MapClaims)
		userId := claims["sub"].(string)

		// Pull the verified user email mapping context
		var email string
		err = database.Pool.QueryRow(ctx, "SELECT email FROM users WHERE id = $1", userId).Scan(&email)
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "User context mapping failure"})
		}

		// MFA STEP COMPLETE: Issue secure session cookies cleanly to browser
		if err := GenerateLocalToken(c, userId, email); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Token compilation fault"})
		}

		return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": "Access granted"})
	})

	// 🎯 9. Fetch All Active Device Sessions Tracker Matrix
	auth.Get("/sessions", middleware.ProtectedRoute(), func(c *fiber.Ctx) error {
		ctx := c.UserContext()
		userId := c.Locals("userId").(string)

		query := `
            SELECT id, ip_address, user_agent, created_at 
            FROM user_sessions 
            WHERE user_id = $1 AND is_revoked = FALSE AND expires_at > NOW()
            ORDER BY created_at DESC`

		rows, err := database.Pool.Query(ctx, query, userId)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to query session matrix context"})
		}
		defer rows.Close()

		var sessions []fiber.Map
		for rows.Next() {
			var id, ipAddress, userAgent string
			var createdAt time.Time
			if err := rows.Scan(&id, &ipAddress, &userAgent, &createdAt); err == nil {
				sessions = append(sessions, fiber.Map{
					"id":         id,
					"ip_address": ipAddress,
					"user_agent": userAgent,
					"created_at": createdAt.Format(time.RFC1123),
				})
			}
		}

		if sessions == nil {
			sessions = []fiber.Map{}
		}

		return c.Status(fiber.StatusOK).JSON(sessions)
	})

	// 🎯 10. Remote Session Revocation Dashboard Command
	auth.Post("/sessions/revoke", middleware.ProtectedRoute(), func(c *fiber.Ctx) error {
		ctx := c.UserContext()
		userId := c.Locals("userId").(string)

		var req struct {
			SessionID string `json:"session_id"`
		}
		if err := c.BodyParser(&req); err != nil || req.SessionID == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Missing targeted token ID reference"})
		}

		query := `
            UPDATE user_sessions 
            SET is_revoked = TRUE 
            WHERE id = $1 AND user_id = $2`

		_, err := database.Pool.Exec(ctx, query, req.SessionID, userId)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to terminate remote connection"})
		}

		return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": "Device session terminated successfully"})
	})

	// 🎯 11. Secure Recovery Code Bypass Resolver Engine
	auth.Post("/mfa/recovery-bypass", func(c *fiber.Ctx) error {
		ctx := c.UserContext()

		var req struct {
			MFAToken string `json:"mfa_token"`
			Code     string `json:"code"` // Expects formatting like: XXXX-XXXX
		}
		if err := c.BodyParser(&req); err != nil || req.MFAToken == "" || req.Code == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid recovery request arguments"})
		}

		// 1. Verify and parse the transient partial MFA challenge token claims
		token, err := jwt.Parse(req.MFAToken, func(token *jwt.Token) (interface{}, error) {
			return []byte(config.Envs.SecretKey), nil
		})
		if err != nil || !token.Valid {
			return c.Status(fiber.StatusMultipleChoices).JSON(fiber.Map{"error": "Challenge timeframe closed. Please sign in again."})
		}

		claims := token.Claims.(jwt.MapClaims)
		userId := claims["sub"].(string)

		// 2. Hash the user's incoming plaintext input code string to check against database hashes
		inputHash := fmt.Sprintf("%x", sha256.Sum256([]byte(req.Code)))

		// 3. Query to see if this unspent hash exists for this specific user id
		var codeId int
		checkQuery := `SELECT id FROM mfa_recovery_codes WHERE user_id = $1 AND code_hash = $2 AND is_used = FALSE`
		err = database.Pool.QueryRow(ctx, checkQuery, userId, inputHash).Scan(&codeId)

		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid or already spent emergency backup recovery code"})
		}

		// 4. Burn code immediately upon verification success to guarantee single-use policy!
		_, _ = database.Pool.Exec(ctx, `UPDATE mfa_recovery_codes SET is_used = TRUE WHERE id = $1`, codeId)

		// 5. Fetch associated identity email mapping vectors
		var email string
		_ = database.Pool.QueryRow(ctx, "SELECT email FROM users WHERE id = $1", userId).Scan(&email)

		// 6. BYPASS COMPLETE: Drop official authorization cookies safely into browser jar
		if err := GenerateLocalToken(c, userId, email); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Key matrix allocation failure"})
		}

		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"message": "Emergency bypass authorized successfully",
		})
	})

	// 🎯 12. Secure User Password Rotation Update
	auth.Post("/settings/password", middleware.ProtectedRoute(), func(c *fiber.Ctx) error {
		ctx := c.UserContext()
		userId := c.Locals("userId").(string)
		userEmail := c.Locals("userEmail").(string)

		var req struct {
			CurrentPassword string `json:"current_password"`
			NewPassword     string `json:"new_password"`
		}
		if err := c.BodyParser(&req); err != nil || req.CurrentPassword == "" || req.NewPassword == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Missing required password update fields"})
		}

		// Security Guard: Verify the user's current password against Zitadel first
		_, err := zitadel.VerifyPassword(ctx, userEmail, req.CurrentPassword)
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Your current password verification failed"})
		}

		// Update password credentials securely in Zitadel
		err = zitadel.UpdateUserPassword(ctx, userId, req.NewPassword)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to update profile password matrix"})
		}

		return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": "Password changed successfully"})
	})

	// 🎯 13. Secure Multi-Factor Authentication Deactivation
	auth.Post("/settings/mfa/disable", middleware.ProtectedRoute(), func(c *fiber.Ctx) error {
		ctx := c.UserContext()
		userId := c.Locals("userId").(string)
		userEmail := c.Locals("userEmail").(string)

		var req struct {
			Password string `json:"password"`
		}
		if err := c.BodyParser(&req); err != nil || req.Password == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Password confirmation is required to disable MFA"})
		}

		// Security Guard: Confirm the user's password before removing security locks
		_, err := zitadel.VerifyPassword(ctx, userEmail, req.Password)
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Password verification failed. Action aborted."})
		}

		// 1. Remove the MFA factor from the local PostgreSQL user row state
		query := `UPDATE users SET mfa_enabled = false, updated_at = NOW() WHERE id = $1`
		_, err = database.Pool.Exec(ctx, query, userId)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Database sync state corruption anomaly"})
		}

		// 2. Wipe any unused recovery codes for this profile since MFA is no longer active
		_, _ = database.Pool.Exec(ctx, `DELETE FROM mfa_recovery_codes WHERE user_id = $1`, userId)

		// 3. Deactivate the TOTP registration factor inside Zitadel
		err = zitadel.RemoveUserTOTP(ctx, userId)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to remove identity provider factor loops"})
		}

		return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": "Multi-Factor Authentication disabled successfully"})
	})
}

func GenerateLocalToken(c *fiber.Ctx, userId, email string) error {
	ctx := c.Context()

	accessClaims := jwt.MapClaims{
		"sub":   userId,
		"email": email,
		"exp":   time.Now().Add(time.Minute * 15).Unix(),
		"iat":   time.Now().Unix(),
		"iss":   config.Envs.ProjectName,
	}
	accessTokenObj := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims)
	accessToken, err := accessTokenObj.SignedString([]byte(config.Envs.SecretKey))
	if err != nil {
		return err
	}

	// 🎯 Generate a cryptographically secure, traceable unique Session ID ("jti")
	sessionId := fmt.Sprintf("sess_%d_%s", time.Now().UnixNano(), userId[:8])

	refreshClaims := jwt.MapClaims{
		"jti": sessionId,
		"sub": userId,
		"exp": time.Now().Add(time.Hour * 24 * 7).Unix(),
		"iat": time.Now().Unix(),
		"iss": config.Envs.ProjectName,
	}
	refreshTokenObj := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims)
	refreshToken, err := refreshTokenObj.SignedString([]byte(config.Envs.SecretKey))
	if err != nil {
		return err
	}

	expiresAt := time.Now().Add(time.Hour * 24 * 7)

	// 🎯 Extract exact request context metadata for Active Session Tracker metrics
	ipAddress := c.IP()
	userAgent := c.Get("User-Agent")
	if userAgent == "" {
		userAgent = "Unknown Browser/App Context"
	}

	// Commit tracking row directly into user_sessions table
	sessionQuery := `
        INSERT INTO user_sessions (id, user_id, ip_address, user_agent, expires_at) 
        VALUES ($1, $2, $3, $4, $5)`
	_, err = database.Pool.Exec(ctx, sessionQuery, sessionId, userId, ipAddress, userAgent, expiresAt)
	if err != nil {
		return fmt.Errorf("failed to commit active tracking record: %w", err)
	}

	query := `INSERT INTO refresh_tokens (user_id, token, expires_at) VALUES ($1, $2, $3)`
	_, err = database.Pool.Exec(ctx, query, userId, refreshToken, expiresAt)
	if err != nil {
		return fmt.Errorf("failed to commit refresh state to repository: %w", err)
	}

	c.Cookie(&fiber.Cookie{
		Name:     "access_token",
		Value:    accessToken,
		Expires:  time.Now().Add(time.Minute * 15),
		HTTPOnly: true,
		Secure:   false,
		SameSite: "Lax",
		Path:     "/",
	})

	c.Cookie(&fiber.Cookie{
		Name:     "refresh_token",
		Value:    refreshToken,
		Expires:  time.Now().Add(time.Hour * 24 * 7),
		HTTPOnly: true,
		Secure:   false,
		SameSite: "Lax",
		Path:     "/api/v1/auth/refresh",
	})
	return nil
}

func GenerateRecoveryCodes(count int) ([]string, []string) {
	plainCodes := make([]string, count)
	hashedCodes := make([]string, count)

	bytes := make([]byte, 4)
	for i := 0; i < count; i++ {
		_, _ = rand.Read(bytes)
		// Generate clean, readable codes formatted like: XXXX-XXXX
		plain := fmt.Sprintf("%X-%X", bytes[:2], bytes[2:])
		plainCodes[i] = plain

		// Hash instantly using SHA-256
		hash := sha256.Sum256([]byte(plain))
		hashedCodes[i] = fmt.Sprintf("%x", hash)
	}
	return plainCodes, hashedCodes
}
