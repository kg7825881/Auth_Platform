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
	WhapiAPIKey              string
	FrontendURL              string // NEW: Base URL for dynamic ZITADEL OIDC Redirect URIs
	OTPExpirationMinutes     int    // NEW: TTL for cached 6-digit verification codes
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

	// NEW: Parse OTP expiration with a strict 5-minute default for security
	otpExpireMin, err := strconv.Atoi(getEnv("OTP_EXPIRATION_MINUTES", "5"))
	if err != nil {
		otpExpireMin = 5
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
		WhapiAPIKey:              getEnv("WHAPI_API_KEY", ""),
		FrontendURL:              getEnv("FRONTEND_URL", "http://localhost:3000"), // Default to local React dev server
		OTPExpirationMinutes:     otpExpireMin,
	}

	// Fail fast if critical security parameters are missing
	if Envs.SecretKey == "" {
		log.Fatal("CRITICAL CONFIGURATION ERROR: SECRET_KEY property is unconfigured.")
	}
}

// getEnv retrieves the value of the environment variable named by the key.
// It returns the fallback value if the variable is not present.
func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}
