package routes

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/kg7825881/clerk-clone/internal/database"
)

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

func CreateAuthInstanceHandler(c *fiber.Ctx) error {
	var req CreateInstanceRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid payload"})
	}

	// Generate a unique ID for this instance
	instanceID := uuid.New().String()

	// In a real flow, you'd pull the owner_id from the session (JWT)
	ownerID := "usr_khushigupta5320"

	query := `
        INSERT INTO auth_instances (id, owner_id, name, environment, config)
        VALUES ($1, $2, $3, $4, $5)
    `
	// We store the providers/config as a JSONB object
	_, err := database.Pool.Exec(c.Context(), query, instanceID, ownerID, req.AppName, req.Environment, req.Providers)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to create instance"})
	}

	return c.Status(201).JSON(fiber.Map{"instanceId": instanceID})
}
