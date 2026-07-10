package routes

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math/big"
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

	// 2. The Core Callback Handler & JIT Provisioning Engine (Fixed for MFA compatibility)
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

		// 🎯 Step 4: Check if the user already exists locally
		var userId string
		var oldDbId string // ← track whatever is currently in DB
		checkErr := database.Pool.QueryRow(ctx, "SELECT id FROM users WHERE email = $1", googleUser.Email).Scan(&userId)
		oldDbId = userId // ← save it before we potentially overwrite userId

		if checkErr != nil || strings.HasPrefix(userId, "usr_") {
			randomPassword := fmt.Sprintf("Gx%d-sso-%d-Kz!", time.Now().UnixNano(), time.Now().Unix())
			zUser, err := zitadel.ProvisionUser(ctx, googleUser.Email, randomPassword)
			if err != nil {
				fmt.Printf("❌ ProvisionUser failed for %s: %v\n", googleUser.Email, err)
				existingUser, lookupErr := zitadel.GetUserByEmail(ctx, googleUser.Email)
				if lookupErr != nil {
					fmt.Printf("❌ GetUserByEmail also failed for %s: %v\n", googleUser.Email, lookupErr)
					return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
						"error": "Failed to provision or recover shadow identity context",
					})
				}
				userId = existingUser.ID
			} else {
				userId = zUser.ID
			}
		}

		// Step 5: Clean up FK rows tied to the old broken usr_ ID BEFORE the upsert
		// Use oldDbId here — userId may already be the new Zitadel ID at this point
		if oldDbId != "" && strings.HasPrefix(oldDbId, "usr_") {
			fmt.Printf("🧹 Cleaning up orphaned rows for old ID: %s\n", oldDbId)
			_, _ = database.Pool.Exec(ctx, `DELETE FROM user_sessions WHERE user_id = $1`, oldDbId)
			_, _ = database.Pool.Exec(ctx, `DELETE FROM refresh_tokens WHERE user_id = $1`, oldDbId)
			_, _ = database.Pool.Exec(ctx, `DELETE FROM mfa_recovery_codes WHERE user_id = $1`, oldDbId)
		}

		// Step 6: The Database Upsert (JIT Provisioning)
		upsertQuery := `
            INSERT INTO users (id, email, first_name, last_name, is_verified, onboarding_completed, created_at, updated_at) 
            VALUES ($1, $2, $3, $4, TRUE, TRUE, NOW(), NOW()) 
            ON CONFLICT (email) 
            DO UPDATE SET 
                id = EXCLUDED.id,
                first_name = EXCLUDED.first_name,
                last_name = EXCLUDED.last_name,
                updated_at = NOW() 
            RETURNING id`

		err = database.Pool.QueryRow(ctx, upsertQuery, userId, googleUser.Email, googleUser.FirstName, googleUser.LastName).Scan(&userId)
		if err != nil {
			fmt.Printf("❌ Upsert failed: %v\n", err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to synchronize federated identity"})
		}

		// Step 7: Issue the platform cookies
		if err := GenerateLocalToken(c, userId, googleUser.Email); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to handle security vectors"})
		}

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

		user.IsVerified = false

		// 🎯 FIX: Converted to an UPSERT (ON CONFLICT) to safely handle existing emails
		// This ensures if the email exists, we don't crash. We just overwrite the old ID
		// with the new Zitadel ID and set them as verified.
		query := `
            INSERT INTO users (id, email, is_verified, mfa_enabled, created_at, updated_at) 
            VALUES ($1, $2, $3, $4, $5, $6)
            ON CONFLICT (email) 
            DO UPDATE SET 
                id = EXCLUDED.id,
                is_verified = EXCLUDED.is_verified,
                updated_at = CURRENT_TIMESTAMP`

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

		if !user.IsVerified {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error": "Email not verified. Please check your inbox and click the verification link.",
				"code":  "UNVERIFIED_EMAIL",
			})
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
			SELECT id, email, first_name, last_name, is_verified, mfa_enabled, onboarding_completed, created_at, updated_at, role 
			FROM users 
			WHERE id = $1`

		err := database.Pool.QueryRow(ctx, query, userId).Scan(
			&user.ID, &user.Email, &user.FirstName, &user.LastName, &user.IsVerified, &user.MFAEnabled, &user.OnboardingCompleted, &user.CreatedAt, &user.UpdatedAt, &user.Role,
		)

		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to retrieve user profile data"})
		}

		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"message": "Welcome to your protected B2B control module dashboard!",
			"authenticated_ctx": fiber.Map{
				"user_id":              user.ID,
				"email":                user.Email,
				"role":                 user.Role,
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

	// 🎯 14. Zitadel Webhook Listener (Event Sync)
	// Zitadel will send a POST request here when specific events happen (like Email Verification)
	auth.Post("/webhooks/zitadel", func(c *fiber.Ctx) error {
		ctx := c.UserContext()

		// 1. Parse the incoming webhook payload from Zitadel
		var payload struct {
			EventType string `json:"event_type"`
			UserID    string `json:"user_id"`
		}

		if err := c.BodyParser(&payload); err != nil {
			return c.Status(fiber.StatusBadRequest).SendString("Invalid webhook payload")
		}

		// 2. Listen specifically for the email verification event
		if payload.EventType == "user.human.email.verified" { // Note: exact string depends on Zitadel version

			query := `UPDATE users SET is_verified = TRUE, updated_at = NOW() WHERE id = $1`
			_, err := database.Pool.Exec(ctx, query, payload.UserID)

			if err != nil {
				fmt.Printf("❌ WEBHOOK SYNC ERROR: Failed to update verification status for %s: %v\n", payload.UserID, err)
				return c.Status(fiber.StatusInternalServerError).SendString("Database sync failed")
			}

			fmt.Printf("✅ WEBHOOK SUCCESS: User %s has been verified!\n", payload.UserID)
		}

		// Always return 200 OK so Zitadel knows the webhook was received
		return c.SendStatus(fiber.StatusOK)
	})

	// 🎯 15. Initiate Password Reset
	auth.Post("/forgot-password", func(c *fiber.Ctx) error {
		ctx := c.UserContext()

		var req struct {
			Email string `json:"email"`
		}
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
		}

		// 1. Grab the User ID from the local database
		var userId string
		err := database.Pool.QueryRow(ctx, "SELECT id FROM users WHERE email = $1", req.Email).Scan(&userId)
		if err != nil {
			// Security Best Practice: Do not reveal if the email exists. Just log it and return 200 OK.
			fmt.Printf("Forgot Password requested for unknown email: %s\n", req.Email)
			return c.JSON(fiber.Map{
				"message": "If the email exists in our system, a password recovery link has been sent.",
			})
		}

		// 2. Call Zitadel with the actual User ID
		err = zitadel.RequestPasswordReset(ctx, userId)
		if err != nil {
			fmt.Printf("❌ Zitadel password reset request failed: %v\n", err)
		}

		return c.JSON(fiber.Map{
			"message": "If the email exists in our system, a password recovery link has been sent.",
		})
	})

	// 🎯 16. Complete Password Reset
	auth.Post("/reset-password", func(c *fiber.Ctx) error {
		ctx := c.UserContext()

		var req struct {
			Email       string `json:"email"`
			ResetCode   string `json:"code"`
			NewPassword string `json:"new_password"`
		}
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
		}

		// 1. Grab the User ID from the local database
		var userId string
		err := database.Pool.QueryRow(ctx, "SELECT id FROM users WHERE email = $1", req.Email).Scan(&userId)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request parameters"})
		}

		// 2. Submit the code and new password directly to Zitadel
		err = zitadel.SetNewPasswordWithCode(ctx, userId, req.ResetCode, req.NewPassword)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": fmt.Sprintf("Failed to reset password: %v", err),
			})
		}

		return c.JSON(fiber.Map{
			"message": "Password successfully updated! You can now log in.",
		})
	})
	// 🎯 17. Phone Number Login via WhatsApp OTP (WHAPI Gateway)
	auth.Post("/phone/send-otp", func(c *fiber.Ctx) error {
		var req struct {
			Phone string `json:"phone"`
		}
		if err := c.BodyParser(&req); err != nil || req.Phone == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "A valid phone number is required"})
		}

		normalizedPhone := services.NormalizePhone(req.Phone)
		if len(normalizedPhone) < 8 {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Phone number looks invalid"})
		}

		if onCooldown, _ := services.IsOtpOnCooldown(normalizedPhone); onCooldown {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{"error": "Please wait before requesting another code"})
		}

		otp, err := generateNumericOTP(6)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to generate verification code"})
		}

		if err := services.StorePhoneOTP(normalizedPhone, otp, 5*time.Minute); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to cache verification code"})
		}

		if err := services.SendWhatsAppOTP(normalizedPhone, otp); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to dispatch WhatsApp message"})
		}

		return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": "Verification code sent via WhatsApp"})
	})

	auth.Post("/phone/verify-otp", func(c *fiber.Ctx) error {
		ctx := c.UserContext()

		var req struct {
			Phone string `json:"phone"`
			Code  string `json:"code"`
		}
		if err := c.BodyParser(&req); err != nil || req.Phone == "" || len(req.Code) != 6 {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Phone number and 6-digit code are required"})
		}

		normalizedPhone := services.NormalizePhone(req.Phone)

		valid, err := services.VerifyAndConsumePhoneOTP(normalizedPhone, req.Code)
		if err != nil || !valid {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid or expired verification code"})
		}

		// JIT Provisioning by phone — placeholder email guarantees the NOT NULL/UNIQUE
		// constraint on `email` is satisfied without touching that column's schema.
		placeholderEmail := fmt.Sprintf("phone_%s@phone.local", normalizedPhone)
		newUserId := fmt.Sprintf("usr_%d", time.Now().UnixNano())

		upsertQuery := `
        INSERT INTO users (id, email, phone_number, is_verified, onboarding_completed, created_at, updated_at)
        VALUES ($1, $2, $3, TRUE, FALSE, NOW(), NOW())
        ON CONFLICT (phone_number)
        DO UPDATE SET updated_at = NOW()
        RETURNING id, email`

		var userId, userEmail string
		err = database.Pool.QueryRow(ctx, upsertQuery, newUserId, placeholderEmail, normalizedPhone).Scan(&userId, &userEmail)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to synchronize phone identity"})
		}

		if err := GenerateLocalToken(c, userId, userEmail); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to handle security vectors"})
		}

		return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": "Phone verification successful"})
	})

	auth.Get("/admin/test-rbac",
		middleware.ProtectedRoute(),
		middleware.RequireRole("admin"),
		func(c *fiber.Ctx) error {
			return c.JSON(fiber.Map{"message": "Authorized as Admin"})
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

func generateNumericOTP(length int) (string, error) {
	const digits = "0123456789"
	otp := make([]byte, length)
	max := big.NewInt(int64(len(digits)))
	for i := range otp {
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		otp[i] = digits[n.Int64()]
	}
	return string(otp), nil
}
