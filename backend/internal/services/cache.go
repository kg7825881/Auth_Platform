package services

import (
	"context"
	"time"

	"github.com/kg7825881/clerk-clone/internal/database"
)

// BlacklistToken writes a compromised/logged-out token signature to Redis
func BlacklistToken(tokenString string, expiration time.Duration) error {
	ctx := context.Background()
	// Set the key with a string value "revoked" and the calculated expiration duration
	err := database.RedisClient.Set(ctx, "blacklist:"+tokenString, "revoked", expiration).Err()
	return err
}

// IsTokenBlacklisted instantly checks if a token signature has been revoked
func IsTokenBlacklisted(tokenString string) (bool, error) {
	ctx := context.Background()
	val, err := database.RedisClient.Get(ctx, "blacklist:"+tokenString).Result()

	// If the key doesn't exist, the token is clean and valid
	if err != nil {
		return false, nil
	}

	return val == "revoked", nil
}
