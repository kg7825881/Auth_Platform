package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	ProjectName              string
	Port                     string
	SecretKey                string
	AccessTokenExpireMinutes int
	DatabaseURL              string
	ZitadelURL               string
	ZitadelAPIKey            string
	ZitadelClientID          string
	ZitadelClientSecret      string
	RedisURL                 string
	GoogleClientID           string
	GoogleClientSecret       string
}

// Envs holds the parsed configuration properties globally in memory
var Envs *Config

func LoadConfig() {
	// Attempt to load .env file if present
	if err := godotenv.Load(); err != nil {
		log.Println("Note: No .env configuration file discovered. Relying on host environment variables.")
	}

	expireMin, err := strconv.Atoi(getEnv("ACCESS_TOKEN_EXPIRE_MINUTES", "15"))
	if err != nil {
		expireMin = 15
	}

	Envs = &Config{
		ProjectName:              getEnv("PROJECT_NAME", "Clerk-Clone B2B Core"),
		Port:                     getEnv("PORT", ":8000"),
		SecretKey:                getEnv("SECRET_KEY", ""),
		AccessTokenExpireMinutes: expireMin,
		DatabaseURL:              getEnv("DATABASE_URL", ""),
		ZitadelURL:               getEnv("ZITADEL_INSTANCE_URL", "http://localhost:8080"),
		ZitadelAPIKey:            getEnv("ZITADEL_API_KEY", ""),
		ZitadelClientID:          getEnv("ZITADEL_CLIENT_ID", ""),
		ZitadelClientSecret:      getEnv("ZITADEL_CLIENT_SECRET", ""),
		RedisURL:                 getEnv("REDIS_URL", "localhost:6379"),
		GoogleClientID:           getEnv("GOOGLE_CLIENT_ID", ""),
		GoogleClientSecret:       getEnv("GOOGLE_CLIENT_SECRET", ""),
	}

	// Fail fast if critical security parameters are missing
	if Envs.SecretKey == "" {
		log.Fatal("CRITICAL CONFIGURATION ERROR: SECRET_KEY property is unconfigured.")
	}
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}
