package routes

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"log"
	"math/big"
	"regexp"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/kg7825881/clerk-clone/internal/config"
	"github.com/kg7825881/clerk-clone/internal/database"
)

// OnboardStartRequest represents the data collected from Steps 1 & 2 of the wizard
type OnboardStartRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"` // We will stage this temporarily
	Name     string `json:"name"`
	City     string `json:"city"`
	State    string `json:"state"`
	Phone    string `json:"phone"`
	UseCase  string `json:"use_case"` // developer, student, enterprise
}

// OnboardVerifyRequest represents the payload for the OTP verification
type OnboardVerifyRequest struct {
	Email string `json:"email"`
	OTP   string `json:"otp"`
}

func SetupOnboardingRoutes(router fiber.Router) {
	onboardGroup := router.Group("/onboard")

	// POST /api/v1/onboard/start -> Step 1: Capture data, generate username, send OTP
	onboardGroup.Post("/start", startOnboardingHandler)

	// POST /api/v1/onboard/verify -> Step 2: Validate OTP and finalize account creation
	onboardGroup.Post("/verify", verifyOnboardingHandler)
}

func startOnboardingHandler(c *fiber.Ctx) error {
	var req OnboardStartRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request payload"})
	}

	// 1. Basic Validation
	if req.Email == "" || req.Password == "" || req.Name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Email, Password, and Name are strictly required"})
	}

	ctx := context.Background()

	// 2. Auto-Generate Unique Username
	username := generateUniqueUsername(req.Name, req.Email)

	// In a production environment, you would run a quick SQL query here to ensure
	// `username` doesn't already exist in Postgres. For safety, the 4 random digits make collisions rare.

	// 3. Generate 6-Digit OTP
	otpCode := generate6DigitOTP()

	// 4. Stage Data in Redis (The "Waiting Room")
	// We bundle everything they submitted + their new username into a JSON string
	stagedData := map[string]interface{}{
		"email":    req.Email,
		"password": req.Password, // Note: In production, hash this with bcrypt before staging
		"name":     req.Name,
		"username": username,
		"city":     req.City,
		"state":    req.State,
		"phone":    req.Phone,
		"use_case": req.UseCase,
	}

	stagedJSON, _ := json.Marshal(stagedData)

	// Save the user data state in Redis for 15 minutes
	redisDataKey := fmt.Sprintf("onboard:data:%s", req.Email)
	err := database.RedisClient.Set(ctx, redisDataKey, stagedJSON, 15*time.Minute).Err()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to stage user initialization data"})
	}

	// Save the OTP mapped to their email (using the configured expiration)
	redisOTPKey := fmt.Sprintf("onboard:otp:%s", req.Email)
	expiration := time.Duration(config.Envs.OTPExpirationMinutes) * time.Minute
	err = database.RedisClient.Set(ctx, redisOTPKey, otpCode, expiration).Err()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to generate security token"})
	}

	// 5. Send the OTP (Mocked for now)
	// Here is where you would hook in SendGrid/Resend for Email, or your Whapi key for WhatsApp.
	sendMockEmail(req.Email, otpCode)

	// 6. Return success to the frontend wizard to proceed to the OTP input screen
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message":  "Registration staged. OTP sent to inbox.",
		"username": username, // Send it back so the frontend can display: "We generated this username for you!"
		"email":    req.Email,
	})
}

// generateUniqueUsername takes a real name (e.g. "John Doe") or email and makes "johndoe8492"
func generateUniqueUsername(name string, email string) string {
	// Lowercase and strip all non-alphanumeric characters
	reg := regexp.MustCompile("[^a-zA-Z0-9]+")
	base := reg.ReplaceAllString(strings.ToLower(name), "")

	if base == "" {
		// Fallback to email prefix if name parsing fails
		parts := strings.Split(email, "@")
		base = reg.ReplaceAllString(strings.ToLower(parts[0]), "")
	}

	// Generate a secure random 4 digit number (1000 - 9999)
	n, err := rand.Int(rand.Reader, big.NewInt(9000))
	if err != nil {
		return fmt.Sprintf("%s1024", base) // Safe fallback
	}

	return fmt.Sprintf("%s%d", base, n.Int64()+1000)
}

// generate6DigitOTP generates a secure, cryptographically random 6 digit string
func generate6DigitOTP() string {
	n, err := rand.Int(rand.Reader, big.NewInt(900000))
	if err != nil {
		return "123456" // Fallback if crypto/rand fails (rare)
	}
	return fmt.Sprintf("%06d", n.Int64()+100000)
}

// sendMockEmail acts as a console-logger for testing until SMTP/Whapi is wired up
func sendMockEmail(targetEmail string, otp string) {
	log.Println("=====================================================")
	log.Printf("📧 MOCK EMAIL DISPATCHED TO: %s\n", targetEmail)
	log.Printf("🔐 YOUR VERIFICATION CODE IS: %s\n", otp)
	log.Println("=====================================================")
}

// ==========================================
// 🛡️ THE VERIFICATION ENGINE (STEP 2)
// ==========================================

func verifyOnboardingHandler(c *fiber.Ctx) error {
	var req OnboardVerifyRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request payload"})
	}

	ctx := context.Background()

	// 1. Verify OTP in Redis
	redisOTPKey := fmt.Sprintf("onboard:otp:%s", req.Email)
	storedOTP, err := database.RedisClient.Get(ctx, redisOTPKey).Result()
	if err != nil || storedOTP != req.OTP {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid or expired 6-digit verification code"})
	}

	// 2. Retrieve Staged Data from the "Waiting Room"
	redisDataKey := fmt.Sprintf("onboard:data:%s", req.Email)
	stagedJSON, err := database.RedisClient.Get(ctx, redisDataKey).Result()
	if err != nil {
		return c.Status(fiber.StatusRequestTimeout).JSON(fiber.Map{"error": "Onboarding session expired. Please restart registration."})
	}

	var stagedData map[string]interface{}
	if err := json.Unmarshal([]byte(stagedJSON), &stagedData); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to parse staged data"})
	}

	// 3. Safe Extraction of Metadata
	email := stagedData["email"].(string)
	name := stagedData["name"].(string)
	username := stagedData["username"].(string)
	city := stagedData["city"].(string)
	state := stagedData["state"].(string)
	phone := stagedData["phone"].(string)
	useCase := stagedData["use_case"].(string)

	// 4. (Mock) ZITADEL Creation -> In Phase 4, we will wire up the real ZITADEL SDK here!
	// For now, we simulate a successful ZITADEL creation by generating a mock ID.
	mockZitadelUserID := fmt.Sprintf("usr_%s", username)

	// 5. Commit to PostgreSQL
	// We explicitly set CURRENT_TIMESTAMP for both created_at and updated_at
	query := `
		INSERT INTO users (id, email, name, username, city, state, phone, use_case, onboarding_status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 'active', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
		ON CONFLICT (email) DO UPDATE SET 
			username = EXCLUDED.username,
			city = EXCLUDED.city,
			state = EXCLUDED.state,
			phone = EXCLUDED.phone,
			use_case = EXCLUDED.use_case,
			onboarding_status = 'active',
			updated_at = CURRENT_TIMESTAMP;
	`

	_, err = database.Pool.Exec(ctx, query, mockZitadelUserID, email, name, username, city, state, phone, useCase)
	if err != nil {
		log.Printf("❌ Database Insertion Error: %v\n", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to finalize account in core database"})
	}

	// ==========================================
	// 6. GENERATE MOCK JWT SESSION (NEW)
	// ==========================================
	claims := jwt.MapClaims{
		"sub":   mockZitadelUserID,
		"email": email,
		"role":  "admin",
		"exp":   time.Now().Add(time.Duration(config.Envs.AccessTokenExpireMinutes) * time.Minute).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(config.Envs.SecretKey))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to generate session"})
	}

	// 7. SET HTTP-ONLY COOKIES
	// We set both access_token and refresh_token to satisfy your Axios interceptors
	c.Cookie(&fiber.Cookie{
		Name:     "access_token",
		Value:    tokenString,
		Expires:  time.Now().Add(time.Duration(config.Envs.AccessTokenExpireMinutes) * time.Minute),
		HTTPOnly: true,
		Secure:   false, // Set to true in production (requires HTTPS)
		SameSite: "Lax",
		Path:     "/",
	})

	c.Cookie(&fiber.Cookie{
		Name:     "refresh_token",
		Value:    tokenString, // Mocking the refresh token with the same JWT for now
		Expires:  time.Now().Add(time.Hour * 24 * 7),
		HTTPOnly: true,
		Secure:   false,
		SameSite: "Lax",
		Path:     "/",
	})

	// 8. Cleanup (Burn the tokens)
	database.RedisClient.Del(ctx, redisOTPKey, redisDataKey)

	// 9. Return Success
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "Verification successful. Session established.",
		"user": fiber.Map{
			"id":       mockZitadelUserID,
			"username": username,
			"email":    email,
		},
	})
}
