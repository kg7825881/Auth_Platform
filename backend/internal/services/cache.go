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

// StorePhoneOTP saves a one-time passcode for a phone number with a short expiration
func StorePhoneOTP(phone, otp string, expiration time.Duration) error {
	ctx := context.Background()
	return database.RedisClient.Set(ctx, "phone_otp:"+phone, otp, expiration).Err()
}

// VerifyAndConsumePhoneOTP checks the submitted code and deletes it on success (single-use)
func VerifyAndConsumePhoneOTP(phone, code string) (bool, error) {
	ctx := context.Background()
	stored, err := database.RedisClient.Get(ctx, "phone_otp:"+phone).Result()
	if err != nil {
		return false, nil // expired or never sent
	}
	if stored != code {
		return false, nil
	}
	_ = database.RedisClient.Del(ctx, "phone_otp:"+phone).Err()
	return true, nil
}

// IsOtpOnCooldown prevents spamming WhatsApp by blocking resends within ~60s of the last code
func IsOtpOnCooldown(phone string) (bool, error) {
	ctx := context.Background()
	ttl, err := database.RedisClient.TTL(ctx, "phone_otp:"+phone).Result()
	if err != nil {
		return false, err
	}
	return ttl > 4*time.Minute, nil // a 5-minute TTL with >4min left means it was just sent
}
