package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/kg7825881/clerk-clone/internal/config"
	"github.com/kg7825881/clerk-clone/internal/database"
	"github.com/kg7825881/clerk-clone/internal/middleware" // 👈 1. ADD THIS IMPORT
	"github.com/kg7825881/clerk-clone/internal/routes"
)

func main() {
	config.LoadConfig()
	database.ConnectDB()
	database.ConnectRedis()
	defer database.Pool.Close()

	app := fiber.New(fiber.Config{
		AppName:      config.Envs.ProjectName,
		ServerHeader: "Go-Engine-Core",
	})

	// 🛡️ 2. ADD THIS LINE: Apply Global Rate Limiting to ALL incoming traffic
	app.Use(middleware.GlobalRateLimiter())

	// 🎯 CLEANED UP: Exactly ONE united CORS configuration mapping layer!
	app.Use(cors.New(cors.Config{
		// Explicitly list all trusted development domains separated by a comma and a space
		AllowOrigins:     "http://localhost:3000, http://localhost:5173",
		AllowHeaders:     "Origin, Content-Type, Accept, Authorization, X-Requested-With",
		AllowMethods:     "GET, POST, PUT, DELETE, OPTIONS",
		AllowCredentials: true,
	}))

	apiV1 := app.Group("/api/v1")
	routes.RegisterAuthRoutes(apiV1)
	routes.RegisterTenantRoutes(apiV1)
	routes.SetupOnboardingRoutes(apiV1)
	apiV1.Post("/instances", routes.CreateAuthInstanceHandler)
	apiV1.Get("/instances", routes.GetAuthInstancesHandler)

	app.Get("/api/v1/health", func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"status":       "online",
			"gateway":      config.Envs.ProjectName,
			"performance":  "Sub-millisecond routing latency profiles",
			"architecture": "Decoupled Hybrid Core",
		})
	})

	// 6. Execute network port execution loops
	log.Printf("Booting network server pipeline engine on port %s", config.Envs.Port)
	if err := app.Listen(config.Envs.Port); err != nil {
		log.Fatalf("Fatal error initializing port framework listener: %v", err)
	}
}
