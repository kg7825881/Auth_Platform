package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/kg7825881/clerk-clone/internal/config"
	"github.com/kg7825881/clerk-clone/internal/models"
)

type ZitadelService struct {
	BaseURL string
	APIKey  string
}

// NewZitadelService instantiates our custom identity integration manager
func NewZitadelService() *ZitadelService {
	return &ZitadelService{
		BaseURL: config.Envs.ZitadelURL,
		APIKey:  config.Envs.ZitadelAPIKey,
	}
}

// RegisterTOTP initializes a fresh TOTP authenticator device setup factor in Zitadel (V2 Specs)
func (s *ZitadelService) RegisterTOTP(ctx context.Context, userId string) (string, string, error) {
	url := fmt.Sprintf("%s/v2beta/users/%s/totp", s.BaseURL, userId)
	req, err := http.NewRequestWithContext(ctx, "POST", url, nil)
	if err != nil {
		return "", "", err
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", s.APIKey))

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", "", fmt.Errorf("network error hitting Zitadel TOTP setup: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		return "", "", fmt.Errorf("Zitadel rejected TOTP setup with code %d: %s", resp.StatusCode, string(body))
	}

	var result struct {
		Secret string `json:"secret"`
		URI    string `json:"uri"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return "", "", err
	}

	return result.Secret, result.URI, nil
}

// VerifyTOTP handles the cryptographic 6-digit passcode validation pass natively against Zitadel
func (s *ZitadelService) VerifyTOTP(ctx context.Context, userId, code string) error {
	url := fmt.Sprintf("%s/v2beta/users/%s/totp/verify", s.BaseURL, userId)

	payload := map[string]string{"code": code}
	jsonBody, _ := json.Marshal(payload)

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonBody))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", s.APIKey))

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("network failure during verification route logic: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("verification rejected by identity core with status %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

// ProvisionUser abstracts the core OIDC user registration machinery entirely in Go
func (s *ZitadelService) ProvisionUser(ctx context.Context, email, password string) (*models.User, error) {
	url := fmt.Sprintf("%s/v2beta/users/human", s.BaseURL)

	payload := map[string]interface{}{
		"username": email,
		"profile": map[string]interface{}{
			"givenName":  "Enterprise",
			"familyName": "Developer",
		},
		"email": map[string]interface{}{
			"email":           email,
			"isEmailVerified": true,
		},
		"password": map[string]interface{}{
			"password":       password,
			"changeRequired": false,
		},
	}

	jsonBody, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to serialize registration request payloads: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", s.APIKey))

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("network execution failure routing to Zitadel engine: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("identity platform rejected provision loop with status code: %d", resp.StatusCode)
	}

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	userId, ok := result["id"].(string)
	if !ok || userId == "" {
		userId, _ = result["userId"].(string)
	}

	if userId == "" {
		return nil, fmt.Errorf("unexpected Zitadel response structure, missing user identifier. Received: %v", result)
	}

	return &models.User{
		ID:         userId,
		Email:      email,
		IsVerified: false,
		MFAEnabled: false,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}, nil
}

// VerifyPassword checks a user's credentials directly, bypassing frontend verification state requirements
func (s *ZitadelService) VerifyPassword(ctx context.Context, email, password string) (string, error) {
	endpointURL := fmt.Sprintf("%s/v2beta/sessions", s.BaseURL)

	payload := map[string]interface{}{
		"checks": map[string]interface{}{
			"user": map[string]interface{}{
				"loginName": email,
			},
			"password": map[string]interface{}{
				"password": password,
			},
		},
	}

	jsonBody, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, "POST", endpointURL, bytes.NewBuffer(jsonBody))
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", s.APIKey))

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	bodyBytes, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("zitadel rejected: %d — %s", resp.StatusCode, string(bodyBytes))
	}

	var result map[string]interface{}
	json.Unmarshal(bodyBytes, &result)

	// --- 🚀 FIXED & OPTIMIZED EXTRACTOR LOOKUP TREE START ---
	sessionId, _ := result["sessionId"].(string)

	var userId string

	// 1. First Attempt: Extract natively if factors are already present
	if factors, ok := result["factors"].(map[string]interface{}); ok {
		if userFactor, ok := factors["user"].(map[string]interface{}); ok {
			userId, _ = userFactor["id"].(string)
		}
	}

	// 2. Second Attempt: Fallback directly to details.resourceOwner if primary factors are empty
	if userId == "" {
		if details, ok := result["details"].(map[string]interface{}); ok {
			userId, _ = details["resourceOwner"].(string)
		}
	}

	// 3. Third Attempt: If userId still empty but sessionId exists, fallback query session store
	if userId == "" && sessionId != "" {
		var err error
		userId, err = s.GetUserIDFromSession(ctx, sessionId)
		if err != nil {
			return "", fmt.Errorf("could not resolve user from session: %w", err)
		}
	}
	// --- 🚀 FIXED & OPTIMIZED EXTRACTOR LOOKUP TREE END ---

	if userId == "" {
		return "", fmt.Errorf("could not extract user ID from session response: %s", string(bodyBytes))
	}

	return userId, nil
}

// 🎯 ADDED: GetUserIDFromSession queries Zitadel's session store backplane to extract active session metadata profiles
func (s *ZitadelService) GetUserIDFromSession(ctx context.Context, sessionId string) (string, error) {
	url := fmt.Sprintf("%s/v2beta/sessions/%s", s.BaseURL, sessionId)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return "", err
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", s.APIKey))

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("failed to fetch active session context with status code: %d", resp.StatusCode)
	}

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}

	factors, _ := result["factors"].(map[string]interface{})
	userFactor, _ := factors["user"].(map[string]interface{})
	userId, _ := userFactor["id"].(string)

	return userId, nil
}

// UpdateUserPassword resets a user's password via the Zitadel human user management API (Zitadel V2 Specs)
func (s *ZitadelService) UpdateUserPassword(ctx context.Context, userId, newPassword string) error {
	url := fmt.Sprintf("%s/v2beta/users/%s/password", s.BaseURL, userId)

	payload := map[string]interface{}{
		"newPassword": map[string]interface{}{
			"password":       newPassword,
			"changeRequired": false,
		},
	}

	jsonBody, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to serialize password update payload: %w", err)
	}

	// 🎯 FIX: Zitadel V2Beta expects POST here, not PATCH
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonBody))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", s.APIKey))

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("network failure routing password update to Zitadel: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		fmt.Printf("❌ ZITADEL PASSWORD UPDATE REJECTED: status=%d body=%s url=%s\n",
			resp.StatusCode, string(body), url)
		return fmt.Errorf("Zitadel rejected password update with status %d: %s",
			resp.StatusCode, string(body))
	}

	return nil
}

// RemoveUserTOTP deregisters the active TOTP authenticator factor for a given user in Zitadel
func (s *ZitadelService) RemoveUserTOTP(ctx context.Context, userId string) error {
	url := fmt.Sprintf("%s/v2beta/users/%s/totp", s.BaseURL, userId)

	req, err := http.NewRequestWithContext(ctx, "DELETE", url, nil)
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", s.APIKey))

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("network failure routing TOTP removal to Zitadel: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("Zitadel rejected TOTP removal with status %d: %s", resp.StatusCode, string(body))
	}

	return nil
}
