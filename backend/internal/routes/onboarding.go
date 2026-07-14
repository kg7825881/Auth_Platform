package routes

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/kg7825881/clerk-clone/internal/config"
	"github.com/kg7825881/clerk-clone/internal/database"
)

type OnboardStartRequest struct {
	Email     string `json:"email"`
	Password  string `json:"password"`
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
	Name      string `json:"name"`
	City      string `json:"city"`
	State     string `json:"state"`
	Phone     string `json:"phone"`
	UseCase   string `json:"use_case"`
}

type OnboardVerifyPhoneRequest struct {
	Email string `json:"email"`
	OTP   string `json:"otp"`
}

type OnboardVerifyRequest struct {
	Email           string `json:"email"`
	Username        string `json:"username"`
	UseCase         string `json:"useCase"`
	DiscoverySource string `json:"discoverySource"`
}

func SetupOnboardingRoutes(router fiber.Router) {
	onboardGroup := router.Group("/onboard")
	onboardGroup.Post("/start", StartOnboardingHandler)
	onboardGroup.Post("/verify-phone", VerifyPhoneOTPHandler)
	onboardGroup.Post("/verify", VerifyOnboardingHandler)
}

// 1. START ONBOARDING: Stages data and triggers Twilio SMS OTP
func StartOnboardingHandler(c *fiber.Ctx) error {
	var req OnboardStartRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request payload"})
	}

	if req.FirstName == "" && req.Name != "" {
		parts := strings.Fields(req.Name)
		if len(parts) > 0 {
			req.FirstName = parts[0]
			if len(parts) > 1 {
				req.LastName = strings.Join(parts[1:], " ")
			}
		}
	}
	fullName := strings.TrimSpace(fmt.Sprintf("%s %s", req.FirstName, req.LastName))

	if req.Email == "" || req.Password == "" || req.Phone == "" || fullName == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Email, Password, Phone, and Name are required"})
	}

	ctx := context.Background()

	stagedData := map[string]interface{}{
		"email":      req.Email,
		"password":   req.Password,
		"first_name": req.FirstName,
		"last_name":  req.LastName,
		"name":       fullName,
		"city":       req.City,
		"state":      req.State,
		"phone":      req.Phone,
		"use_case":   req.UseCase,
	}

	stagedJSON, _ := json.Marshal(stagedData)
	database.RedisClient.Set(ctx, fmt.Sprintf("onboard:data:%s", req.Email), stagedJSON, 20*time.Minute)

	// 📱 CALL TWILIO VERIFY ENGINE
	err := sendTwilioOTP(req.Phone)
	if err != nil {
		log.Printf("❌ Twilio SDK Dispatch Error: %v\n", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to send SMS verification token via Twilio."})
	}

	log.Printf("📟 Twilio verification token securely dispatched to: %s\n", req.Phone)
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": "Verification token sent to your phone."})
}

// 2. VERIFY PHONE OTP: Confirms code against Twilio Verify API
func VerifyPhoneOTPHandler(c *fiber.Ctx) error {
	var req OnboardVerifyPhoneRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid payload"})
	}

	ctx := context.Background()
	stagedJSON, err := database.RedisClient.Get(ctx, fmt.Sprintf("onboard:data:%s", req.Email)).Result()
	if err != nil {
		return c.Status(fiber.StatusRequestTimeout).JSON(fiber.Map{"error": "Session expired"})
	}

	var stagedData map[string]interface{}
	json.Unmarshal([]byte(stagedJSON), &stagedData)
	phone := stagedData["phone"].(string)

	// 🔍 CHECK CODE WITH TWILIO
	isValid, err := checkTwilioOTP(phone, req.OTP)
	if err != nil || !isValid {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid or expired 6-digit code."})
	}

	database.RedisClient.Set(ctx, fmt.Sprintf("onboard:phone_verified:%s", req.Email), "true", 15*time.Minute)
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": "Phone number successfully authenticated."})
}

// 3. FINAL VERIFY & PROFILE CREATION
func VerifyOnboardingHandler(c *fiber.Ctx) error {
	var req OnboardVerifyRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request payload"})
	}

	ctx := context.Background()
	verifiedFlag, err := database.RedisClient.Get(ctx, fmt.Sprintf("onboard:phone_verified:%s", req.Email)).Result()
	if err != nil || verifiedFlag != "true" {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "Verification incomplete"})
	}

	redisDataKey := fmt.Sprintf("onboard:data:%s", req.Email)
	stagedJSON, _ := database.RedisClient.Get(ctx, redisDataKey).Result()

	var stagedData map[string]interface{}
	json.Unmarshal([]byte(stagedJSON), &stagedData)

	email := stagedData["email"].(string)
	firstName, _ := stagedData["first_name"].(string)
	lastName, _ := stagedData["last_name"].(string)
	name := stagedData["name"].(string)
	city := stagedData["city"].(string)
	state := stagedData["state"].(string)
	phone := stagedData["phone"].(string)

	finalUsername := strings.TrimPrefix(strings.TrimSpace(req.Username), "@")

	cleanUUID := strings.ReplaceAll(uuid.New().String(), "-", "")[:12]
	mockZitadelUserID := fmt.Sprintf("usr_%s", cleanUUID)

	// Persist context row to local database
	query := `
		INSERT INTO users (id, email, first_name, last_name, name, username, city, state, phone, use_case, discovery_source, onboarding_status, is_phone_verified, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, 'active', true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);
	`
	_, err = database.Pool.Exec(ctx, query, mockZitadelUserID, email, firstName, lastName, name, finalUsername, city, state, phone, req.UseCase, req.DiscoverySource)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to write user row"})
	}

	claims := jwt.MapClaims{
		"sub":   mockZitadelUserID,
		"email": email,
		"exp":   time.Now().Add(time.Hour * 1).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, _ := token.SignedString([]byte(config.Envs.SecretKey))

	c.Cookie(&fiber.Cookie{Name: "access_token", Value: tokenString, HTTPOnly: true, SameSite: "Lax", Path: "/"})
	database.RedisClient.Del(ctx, redisDataKey, fmt.Sprintf("onboard:phone_verified:%s", req.Email))

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"message": "Workspace ready.", "user": fiber.Map{"id": mockZitadelUserID, "username": finalUsername}})
}

// --- Twilio REST Pipeline Functions ---

func sendTwilioOTP(phoneNumber string) error {
	accountSid := os.Getenv("TWILIO_ACCOUNT_SID")
	authToken := os.Getenv("TWILIO_AUTH_TOKEN")
	serviceSid := os.Getenv("TWILIO_VERIFY_SERVICE_SID")

	apiURL := fmt.Sprintf("https://verify.twilio.com/v2/Services/%s/Verifications", serviceSid)

	v := url.Values{}
	v.Set("To", phoneNumber)
	v.Set("Channel", "sms")

	rb := strings.NewReader(v.Encode())
	req, _ := http.NewRequest("POST", apiURL, rb)
	req.SetBasicAuth(accountSid, authToken)
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("twilio rejected request with status: %d", resp.StatusCode)
	}
	return nil
}

func checkTwilioOTP(phoneNumber, code string) (bool, error) {
	accountSid := os.Getenv("TWILIO_ACCOUNT_SID")
	authToken := os.Getenv("TWILIO_AUTH_TOKEN")
	serviceSid := os.Getenv("TWILIO_VERIFY_SERVICE_SID")

	apiURL := fmt.Sprintf("https://verify.twilio.com/v2/Services/%s/VerificationCheck", serviceSid)

	v := url.Values{}
	v.Set("To", phoneNumber)
	v.Set("Code", code)

	rb := strings.NewReader(v.Encode())
	req, _ := http.NewRequest("POST", apiURL, rb)
	req.SetBasicAuth(accountSid, authToken)
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	var data map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&data)

	if status, ok := data["status"].(string); ok && status == "approved" {
		return true, nil
	}
	return false, nil
}

func generateUniqueUsername(firstName, lastName, email string) string {
	reg := regexp.MustCompile("[^a-zA-Z0-9]+")
	return fmt.Sprintf("%s%s%s", reg.ReplaceAllString(strings.ToLower(firstName), ""), reg.ReplaceAllString(strings.ToLower(lastName), ""), uuid.New().String()[:4])
}
