package goauth

import (
	"net/http"
	"time"

	"github.com/Cozzytree/goauth/adapters/sqlcore"
	"github.com/Cozzytree/goauth/db"
)

// Config is the top-level configuration for a GoAuth instance.
// It mirrors the structure of better-auth's betterAuth({...}) options so the
// shape stays familiar.
type Config struct {
	// Database is the underlying database connection.  Accepted types:
	//   *pgxpool.Pool          → PostgreSQL via pgx
	//   *mongo.Client          → MongoDB
	//   *sql.DB + SQLDialect   → MySQL / SQLite via database/sql
	//
	// Required: New() panics when this is nil.
	Database any

	// SecondaryStore is an optional fast key-value store (e.g. Redis) used to
	// cache sessions and rate-limit counters.  When nil, everything goes to the
	// primary database.
	SecondaryStore SecondaryStorage

	// SQLDialect selects the SQL placeholder style when Database is a *sql.DB.
	// Use sqlcore.MySQL for MySQL/MariaDB and sqlcore.SQLite for SQLite.
	// Ignored for pgxpool.Pool and mongo.Client.
	SQLDialect sqlcore.Dialect

	// MongoDatabase is the database name used when Database is a *mongo.Client.
	// Required for MongoDB-backed setups.
	MongoDatabase string

	// BasePath is the URL prefix under which all auth routes are mounted.
	// Defaults to "/auth".
	BasePath string

	// Session controls cookie and lifetime behaviour.
	Session SessionConfig

	// EmailVerification configures how email-address verification works.
	// This is a top-level option shared by all plugins that send email links
	// (sign-up verification, email change, etc.).
	EmailVerification EmailVerificationConfig

	// User controls which user-management features are active.
	User UserConfig

	// Plugins is the ordered list of auth plugins to activate.
	// Each plugin contributes its own routes and configuration.
	//
	// Example:
	//   Plugins: []goauth.Plugin{
	//       emailpassword.New(emailpassword.Config{...}),
	//       social.New(social.Config{...}),
	//   }
	Plugins []Plugin

	// RateLimit applies global rate limiting to all auth endpoints.
	// When configured, all requests will be rate limited based on the window
	// and limit settings. If nil, no rate limiting is applied.
	RateLimit *RateLimitConfig

	// TrustedOrigins is a list of origins allowed to make cross-origin requests.
	// CORS headers will only be sent to origins in this list. Use this to
	// configure which frontend domains can access the auth API.
	TrustedOrigins []string
}

// ── EmailVerification ─────────────────────────────────────────────────────────

// EmailVerificationConfig mirrors better-auth's top-level emailVerification
// option.  It is shared by every plugin that sends verification links.
type EmailVerificationConfig struct {
	// SendVerificationEmail is called whenever a verification link must be
	// delivered.  user is the recipient, url is the full click-through link,
	// and token is the raw token (useful for custom link construction).
	//
	// Example:
	//   SendVerificationEmail: func(user *db.User, url, token string) error {
	//       return mailer.Send(user.Email, "Verify your email", url)
	//   }
	SendVerificationEmail func(user *db.User, url, token string) error

	// SendOnSignUp automatically sends a verification email after a new user
	// registers via the email/password plugin.  Defaults to false.
	SendOnSignUp bool

	// SendOnSignIn sends a verification email when an unverified user signs in,
	// instead of immediately blocking them.  Only meaningful when
	// RequireEmailVerification is also true.
	SendOnSignIn bool

	// RequireEmailVerification blocks sign-in until the user has clicked the
	// verification link.  Defaults to false.
	RequireEmailVerification bool

	// AutoSignInAfterVerification creates a new session immediately after the
	// user clicks the verification link, so they land authenticated.
	AutoSignInAfterVerification bool

	// ExpiresIn sets how long a verification token remains valid.
	// Defaults to 24 hours.
	ExpiresIn time.Duration
}

// ── User ──────────────────────────────────────────────────────────────────────

// UserConfig mirrors better-auth's top-level user option.
type UserConfig struct {
	// ChangeEmail controls the email-change flow.
	ChangeEmail ChangeEmailConfig

	// DeleteUser controls account deletion.
	DeleteUser DeleteUserConfig

	// UpdateUser controls profile updates (name, image).
	UpdateUser UpdateUserConfig
}

// ChangeEmailConfig configures the email-change feature.
type ChangeEmailConfig struct {
	// Enabled activates the POST /change-email and GET /verify-email-change
	// routes.  Defaults to false.
	Enabled bool

	// SendChangeEmailVerification is called to deliver the confirmation link to
	// the *new* email address before the change is committed.
	//
	// If nil and Enabled is true, the email is changed immediately without
	// sending a verification link (only suitable for admin flows or trusted
	// environments).
	//
	// Receives: current user, new email address, confirmation url, raw token.
	SendChangeEmailVerification func(user *db.User, newEmail, url, token string) error
}

// DeleteUserConfig configures account deletion.
type DeleteUserConfig struct {
	// Enabled activates the POST /delete-account route.  Defaults to false.
	Enabled bool

	// BeforeDelete is called before the user record and all associated data
	// are removed.  Return a non-nil error to abort the deletion.
	BeforeDelete func(user *db.User) error

	// AfterDelete is called after the user has been removed from the database.
	AfterDelete func(user *db.User) error
}

// UpdateUserConfig configures the profile-update endpoint.
type UpdateUserConfig struct {
	// BeforeUpdate is called before the user record is saved.  Use it to
	// validate or sanitise the incoming fields.  Return a non-nil error to
	// abort the update.
	BeforeUpdate func(user *db.User) error
}

// ── Session ───────────────────────────────────────────────────────────────────

// SessionConfig holds session-cookie settings.
type SessionConfig struct {
	// CookieName overrides the default session-cookie name ("goauth_session").
	CookieName string

	// TTL sets how long a session lives.  Defaults to 30 days.
	TTL time.Duration

	// Secure marks the Set-Cookie header with the Secure flag (HTTPS only).
	Secure bool

	// Domain sets the cookie Domain attribute.
	Domain string

	// SameSite controls the SameSite cookie attribute.
	// Defaults to http.SameSiteLaxMode.
	SameSite http.SameSite
}

// ── SecondaryStorage ──────────────────────────────────────────────────────────

// SecondaryStorage is an optional fast key-value store (e.g. Redis, Valkey,
// Memcached) used to cache sessions so the primary database is not hit on
// every authenticated request.
//
// The interface is intentionally minimal so any KV client can be wrapped with
// a thin adapter.
type SecondaryStorage interface {
	// Get returns the value for key, or ("", false) when not found.
	Get(key string) (string, bool)

	// Set stores value under key.  ttl ≤ 0 means no expiry.
	Set(key, value string, ttl time.Duration)

	// Delete removes the key from the store.
	Delete(key string)
}

// ── RateLimit ──────────────────────────────────────────────────────────────────

// RateLimitConfig configures global rate limiting for all auth endpoints.
type RateLimitConfig struct {
	// Window is the time window in seconds over which the limit is enforced.
	// Defaults to 60 seconds if not set.
	Window int

	// Limit is the maximum number of requests allowed within the window.
	// Defaults to 100 if not set.
	Limit int
}
