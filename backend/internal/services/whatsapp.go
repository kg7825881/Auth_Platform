package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/kg7825881/clerk-clone/internal/config"
)

type whapiMessagePayload struct {
	TypingTime int    `json:"typing_time"`
	To         string `json:"to"`
	Body       string `json:"body"`
}

// SendWhatsAppOTP dispatches a one-time passcode via the WHAPI Cloud gateway.
// Expects phone to already be normalized to digits only.
func SendWhatsAppOTP(phone, otp string) error {
	if config.Envs.WhapiAPIKey == "" {
		return fmt.Errorf("WHAPI_API_KEY is not configured")
	}

	payload := whapiMessagePayload{
		TypingTime: 0,
		To:         phone,
		Body:       fmt.Sprintf("Your verification code is: %s", otp),
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to encode WHAPI payload: %w", err)
	}

	url := fmt.Sprintf("https://gate.whapi.cloud/messages/text?token=%s", config.Envs.WhapiAPIKey)
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(body))
	if err != nil {
		return fmt.Errorf("failed to build WHAPI request: %w", err)
	}
	req.Header.Set("accept", "application/json")
	req.Header.Set("content-type", "application/json")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to reach WHAPI gateway: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return fmt.Errorf("WHAPI gateway returned status %d", resp.StatusCode)
	}
	return nil
}

// NormalizePhone strips everything except digits, e.g. "+1 (555) 123-4567" -> "15551234567"
func NormalizePhone(phone string) string {
	var digits []rune
	for _, r := range phone {
		if r >= '0' && r <= '9' {
			digits = append(digits, r)
		}
	}
	return string(digits)
}
