package routes

import (
	"encoding/json"
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/kg7825881/clerk-clone/internal/config"
	"github.com/kg7825881/clerk-clone/internal/database"
)

// --- Request/Response Models ---

type CreateInstanceRequest struct {
	AppName     string `json:"appName"`
	Environment string `json:"environment"`
	Audience    string `json:"audience"`
	MultiTenant bool   `json:"multiTenant"`
	Providers   struct {
		Email    bool `json:"email"`
		Phone    bool `json:"phone"`
		Username bool `json:"username"`
		Google   bool `json:"google"`
		GitHub   bool `json:"github"`
	} `json:"providers"`
}

type AuthInstanceResponse struct {
	ID          string      `json:"id"`
	Name        string      `json:"name"`
	Environment string      `json:"environment"`
	Config      interface{} `json:"config"` // Used to safely parse the JSONB column
}

// --- Route Handlers ---

// POST /api/v1/instances
func CreateAuthInstanceHandler(c *fiber.Ctx) error {
	var req CreateInstanceRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid payload"})
	}

	instanceID := uuid.New().String()

	// In a real flow, we'd extract this from the JWT.
	// Hardcoded temporarily to match the mock onboarding.
	ownerID := "usr_khushigupta5320"

	query := `
		INSERT INTO auth_instances (id, owner_id, name, environment, config)
		VALUES ($1, $2, $3, $4, $5)
	`
	_, err := database.Pool.Exec(c.Context(), query, instanceID, ownerID, req.AppName, req.Environment, req.Providers)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to create instance"})
	}

	return c.Status(201).JSON(fiber.Map{"instanceId": instanceID})
}

// GET /api/v1/instances
func GetAuthInstancesHandler(c *fiber.Ctx) error {
	// 1. Extract the secure cookie
	cookie := c.Cookies("access_token")
	if cookie == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Missing session cookie"})
	}

	// 2. Parse the JWT to get the user ID
	token, err := jwt.Parse(cookie, func(token *jwt.Token) (interface{}, error) {
		return []byte(config.Envs.SecretKey), nil
	})

	var ownerID string
	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		ownerID = claims["sub"].(string) // "sub" holds our mockZitadelUserID
	} else {
		log.Printf("JWT parsing failed: %v", err)
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid session"})
	}

	// 3. Query PostgreSQL for this specific user's instances
	query := `SELECT id, name, environment, config FROM auth_instances WHERE owner_id = $1`
	rows, err := database.Pool.Query(c.Context(), query, ownerID)
	if err != nil {
		log.Printf("Database error: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to retrieve instances"})
	}
	defer rows.Close()

	// 4. Map the SQL rows to our Go struct
	var instances []AuthInstanceResponse
	for rows.Next() {
		var inst AuthInstanceResponse
		var configBytes []byte // PostgreSQL returns JSONB as a byte array

		if err := rows.Scan(&inst.ID, &inst.Name, &inst.Environment, &configBytes); err != nil {
			log.Printf("Row scan error: %v", err)
			continue
		}

		// Convert the raw bytes back into a manageable JSON object
		json.Unmarshal(configBytes, &inst.Config)
		instances = append(instances, inst)
	}

	// 5. Return exactly what the Next.js frontend expects!
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"instances": instances,
	})
}
