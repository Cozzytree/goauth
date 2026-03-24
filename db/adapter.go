package db

import "context"

// Adapter is the interface every database backend must implement.
// All methods receive a context so callers can propagate cancellation and
// deadlines. Methods that find nothing should return a sentinel error (e.g.
// sql.ErrNoRows, mongo.ErrNoDocuments) so the caller can distinguish "not
// found" from genuine errors.
type Adapter interface {
	// ── User ────────────────────────────────────────────────────────────────

	CreateUser(ctx context.Context, user *User) (*User, error)
	GetUserByID(ctx context.Context, id string) (*User, error)
	GetUserByEmail(ctx context.Context, email string) (*User, error)
	// UpdateUser persists the full User record. Callers must set all fields
	// they want to keep; partial updates are not supported at this level.
	UpdateUser(ctx context.Context, user *User) (*User, error)
	DeleteUser(ctx context.Context, id string) error

	// ── Account ─────────────────────────────────────────────────────────────

	CreateAccount(ctx context.Context, account *Account) (*Account, error)
	// GetAccountByProvider looks up the account by (provider, providerAccountID).
	GetAccountByProvider(ctx context.Context, provider, providerAccountID string) (*Account, error)
	// GetAccountsByUserID returns all accounts belonging to a user.
	GetAccountsByUserID(ctx context.Context, userID string) ([]*Account, error)
	UpdateAccount(ctx context.Context, account *Account) (*Account, error)
	DeleteAccount(ctx context.Context, id string) error

	// ── Session ─────────────────────────────────────────────────────────────

	CreateSession(ctx context.Context, session *Session) (*Session, error)
	GetSessionByToken(ctx context.Context, token string) (*Session, error)
	// ListSessionsByUserID returns all active sessions for a user.
	ListSessionsByUserID(ctx context.Context, userID string) ([]*Session, error)
	DeleteSession(ctx context.Context, token string) error
	DeleteSessionsByUserID(ctx context.Context, userID string) error

	// ── Verification ─────────────────────────────────────────────────────────

	// CreateVerification stores a new verification token.
	// v.Value carries an optional payload (e.g. new email for email-change).
	CreateVerification(ctx context.Context, v *Verification) (*Verification, error)
	// GetVerificationByToken looks up a verification record by its token.
	GetVerificationByToken(ctx context.Context, token string) (*Verification, error)
	// DeleteVerification removes the verification record by its ID.
	DeleteVerification(ctx context.Context, id string) error
	// DeleteVerificationsByIdentifier removes all verification records for an
	// identifier (e.g. all outstanding reset tokens for an email).
	DeleteVerificationsByIdentifier(ctx context.Context, identifier string) error
}
