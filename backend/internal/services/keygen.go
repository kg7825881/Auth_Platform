package services

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

// GenerateAPIKey returns a public prefix ID, a raw plaintext key for the user, and the target SHA-256 database storage hash string.
func GenerateAPIKey(env string) (string, string, string) {
	// 1. Create a traceable unique tracking public identifier prefix
	prefix := fmt.Sprintf("clerk_%s_%s", env[:3], randomHex(4))

	// 2. Generate cryptographically secure random body content byte chunks
	secretBytes := make([]byte, 24)
	_, _ = rand.Read(secretBytes)
	secretValue := hex.EncodeToString(secretBytes)

	// 3. Assemble complete external token: clerk_dev_a1b2c3d4_f5e6...
	plaintextKey := fmt.Sprintf("%s_%s", prefix, secretValue)

	// 4. Compute one-way SHA-256 hash vector string for internal secure verification passes
	hash := sha256.Sum256([]byte(plaintextKey))
	dbHashString := hex.EncodeToString(hash[:])

	return prefix, plaintextKey, dbHashString
}

func randomHex(n int) string {
	bytes := make([]byte, n)
	_, _ = rand.Read(bytes)
	return hex.EncodeToString(bytes)
}
