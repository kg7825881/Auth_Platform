package models

import (
	"time"
)

// ==========================================
// 👤 CORE IDENTITY & AUTHENTICATION MODELS
// ==========================================

// User represents the baseline authentication entity profile payload mapping
type User struct {
	ID                  string    `json:"id"`
	Email               string    `json:"email"`
	FirstName           string    `json:"first_name"`
	LastName            string    `json:"last_name"`
	IsVerified          bool      `json:"is_verified"`
	MFAEnabled          bool      `json:"mfa_enabled"`
	OnboardingCompleted bool      `json:"onboarding_completed"`
	Role                string    `json:"role"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

type RegisterRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

// LoginResponse returns the signed access string and user schema matrix back to the client
type LoginResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	User        User   `json:"user"`
}

// ==========================================
// 🏢 MULTI-TENANT B2B WORKSPACE MODELS
// ==========================================

// Organization handles deep multi-tenant isolation contexts,
// domain-matching automated logic, and active workspace tier categorization.
type Organization struct {
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	Slug          string    `json:"slug"`
	MatchedDomain string    `json:"matched_domain,omitempty"` // Automatically groups users by matching domain (e.g., @apple.com)
	BillingPlan   string    `json:"billing_plan"`             // "free", "startup", "enterprise"
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// Project represents an application workspace environment instance under a parent Organization tenant
type Project struct {
	ID             string    `json:"id"`
	OrganizationID string    `json:"organization_id"`
	Name           string    `json:"name"`
	Environment    string    `json:"environment"` // e.g., "development", "staging", "production"
	CreatedAt      time.Time `json:"created_at"`
}

// OrganizationMembership forms the transactional linkage and RBAC permissions between users and organizations
type OrganizationMembership struct {
	ID             int       `json:"id"`
	OrganizationID string    `json:"organization_id"`
	UserID         string    `json:"user_id"`
	Role           string    `json:"role"` // Explicit B2B roles: "owner", "admin", "member", "billing"
	CreatedAt      time.Time `json:"created_at"`
}

// ProjectAPIKey manages secure programmatic server-to-server auth tokens
type ProjectAPIKey struct {
	ID         string     `json:"id"`
	ProjectID  string     `json:"project_id"`
	KeyHash    string     `json:"-"` // Cryptographically hidden from client JSON responses
	Name       string     `json:"name"`
	IsActive   bool       `json:"is_active"`
	LastUsedAt *time.Time `json:"last_used_at"`
	ExpiresAt  *time.Time `json:"expires_at"`
	CreatedAt  time.Time  `json:"created_at"`
}
