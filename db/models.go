package db

import "time"

// User is the canonical user record.
type User struct {
	ID            string    `json:"id"`
	Email         string    `json:"email"`
	EmailVerified bool      `json:"emailVerified"`
	Name          string    `json:"name"`
	Image         string    `json:"image"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
}

// Account links a User to one authentication provider.
// A user can have multiple accounts (e.g. email + Google + GitHub).
type Account struct {
	ID                   string     `json:"id"`
	UserID               string     `json:"userId"`
	Provider             string     `json:"provider"`          // "email" | "google" | "github" | ...
	ProviderAccountID    string     `json:"providerAccountId"` // provider-specific user ID; email address for the email provider
	PasswordHash         *string    `json:"-"`                 // non-nil only for the "email" provider
	AccessToken          string     `json:"accessToken"`
	RefreshToken         string     `json:"refreshToken"`
	AccessTokenExpiresAt *time.Time `json:"accessTokenExpiresAt,omitempty"`
	Scope                string     `json:"scope"` // space-separated OAuth scopes
	CreatedAt            time.Time  `json:"createdAt"`
	UpdatedAt            time.Time  `json:"updatedAt"`
}

// Session represents an active authenticated session.
type Session struct {
	ID        string    `json:"id"`
	UserID    string    `json:"userId"`
	Token     string    `json:"token"` // opaque random token stored in the cookie
	ExpiresAt time.Time `json:"expiresAt"`
	IPAddress string    `json:"ipAddress"`
	UserAgent string    `json:"userAgent"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// Verification stores time-limited tokens used for email verification,
// password-reset, and email-change flows.
type Verification struct {
	ID         string    `json:"id"`
	Identifier string    `json:"identifier"` // email address the token belongs to
	Token      string    `json:"token"`      // random opaque token sent to the user
	Value      string    `json:"value"`      // arbitrary payload (e.g. new email for email-change)
	ExpiresAt  time.Time `json:"expiresAt"`
	CreatedAt  time.Time `json:"createdAt"`
}
