// Package sqlcore provides a shared SQL implementation of db.Adapter for the
// mysql and sqlite sub-packages.  It is not intended for direct use; prefer
// those sub-packages or the postgres package.
package sqlcore

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	goauthdb "github.com/Cozzytree/goauth/db"
)

// Dialect selects the SQL placeholder style and DDL dialect.
type Dialect int

const (
	Postgres Dialect = iota // uses $1, $2, … placeholders
	MySQL                   // uses ? placeholders
	SQLite                  // uses ? placeholders
)

// SQLAdapter implements db.Adapter on top of a *sql.DB.
type SQLAdapter struct {
	db      *sql.DB
	dialect Dialect
}

// Compile-time check.
var _ goauthdb.Adapter = (*SQLAdapter)(nil)

// New returns a SQLAdapter for the given *sql.DB and Dialect.
func New(db *sql.DB, dialect Dialect) *SQLAdapter {
	return &SQLAdapter{db: db, dialect: dialect}
}

// AutoMigrate creates all goauth tables if they do not already exist.
func (a *SQLAdapter) AutoMigrate(ctx context.Context) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS goauth_users (
			id             TEXT    NOT NULL PRIMARY KEY,
			email          TEXT    NOT NULL UNIQUE,
			email_verified INTEGER NOT NULL DEFAULT 0,
			name           TEXT    NOT NULL DEFAULT '',
			image          TEXT    NOT NULL DEFAULT '',
			created_at     TEXT    NOT NULL,
			updated_at     TEXT    NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS goauth_accounts (
			id                      TEXT NOT NULL PRIMARY KEY,
			user_id                 TEXT NOT NULL REFERENCES goauth_users(id) ON DELETE CASCADE,
			provider                TEXT NOT NULL,
			provider_account_id     TEXT NOT NULL,
			password_hash           TEXT,
			access_token            TEXT NOT NULL DEFAULT '',
			refresh_token           TEXT NOT NULL DEFAULT '',
			access_token_expires_at TEXT,
			scope                   TEXT NOT NULL DEFAULT '',
			created_at              TEXT NOT NULL,
			updated_at              TEXT NOT NULL,
			UNIQUE(provider, provider_account_id)
		)`,
		`CREATE TABLE IF NOT EXISTS goauth_sessions (
			id         TEXT    NOT NULL PRIMARY KEY,
			user_id    TEXT    NOT NULL REFERENCES goauth_users(id) ON DELETE CASCADE,
			token      TEXT    NOT NULL UNIQUE,
			expires_at TEXT    NOT NULL,
			ip_address TEXT    NOT NULL DEFAULT '',
			user_agent TEXT    NOT NULL DEFAULT '',
			created_at TEXT    NOT NULL,
			updated_at TEXT    NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS goauth_verifications (
			id         TEXT NOT NULL PRIMARY KEY,
			identifier TEXT NOT NULL,
			token      TEXT NOT NULL UNIQUE,
			value      TEXT NOT NULL DEFAULT '',
			expires_at TEXT NOT NULL,
			created_at TEXT NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS goauth_verifications_identifier_idx
			ON goauth_verifications (identifier)`,
	}
	for _, stmt := range stmts {
		if _, err := a.db.ExecContext(ctx, stmt); err != nil {
			return err
		}
	}
	return nil
}

// ph returns the placeholder for the n-th parameter (1-based).
func (a *SQLAdapter) ph(n int) string {
	if a.dialect == Postgres {
		return fmt.Sprintf("$%d", n)
	}
	return "?"
}

func now() time.Time { return time.Now().UTC() }

// ── User ──────────────────────────────────────────────────────────────────────

func (a *SQLAdapter) CreateUser(ctx context.Context, u *goauthdb.User) (*goauthdb.User, error) {
	u.CreatedAt = now()
	u.UpdatedAt = u.CreatedAt
	_, err := a.db.ExecContext(ctx,
		fmt.Sprintf(
			`INSERT INTO goauth_users (id, email, email_verified, name, image, created_at, updated_at)
			 VALUES (%s,%s,%s,%s,%s,%s,%s)`,
			a.ph(1), a.ph(2), a.ph(3), a.ph(4), a.ph(5), a.ph(6), a.ph(7),
		),
		u.ID, u.Email, u.EmailVerified, u.Name, u.Image, u.CreatedAt, u.UpdatedAt,
	)
	return u, err
}

func (a *SQLAdapter) GetUserByID(ctx context.Context, id string) (*goauthdb.User, error) {
	row := a.db.QueryRowContext(ctx,
		fmt.Sprintf(
			`SELECT id, email, email_verified, name, image, created_at, updated_at
			 FROM goauth_users WHERE id=%s`, a.ph(1),
		), id,
	)
	return scanUser(row)
}

func (a *SQLAdapter) GetUserByEmail(ctx context.Context, email string) (*goauthdb.User, error) {
	row := a.db.QueryRowContext(ctx,
		fmt.Sprintf(
			`SELECT id, email, email_verified, name, image, created_at, updated_at
			 FROM goauth_users WHERE email=%s`, a.ph(1),
		), email,
	)
	return scanUser(row)
}

func (a *SQLAdapter) UpdateUser(ctx context.Context, u *goauthdb.User) (*goauthdb.User, error) {
	u.UpdatedAt = now()
	_, err := a.db.ExecContext(ctx,
		fmt.Sprintf(
			`UPDATE goauth_users SET email=%s, email_verified=%s, name=%s, image=%s, updated_at=%s
			 WHERE id=%s`,
			a.ph(1), a.ph(2), a.ph(3), a.ph(4), a.ph(5), a.ph(6),
		),
		u.Email, u.EmailVerified, u.Name, u.Image, u.UpdatedAt, u.ID,
	)
	return u, err
}

func (a *SQLAdapter) DeleteUser(ctx context.Context, id string) error {
	_, err := a.db.ExecContext(ctx,
		fmt.Sprintf(`DELETE FROM goauth_users WHERE id=%s`, a.ph(1)), id,
	)
	return err
}

func scanUser(row *sql.Row) (*goauthdb.User, error) {
	u := &goauthdb.User{}
	err := row.Scan(&u.ID, &u.Email, &u.EmailVerified, &u.Name, &u.Image, &u.CreatedAt, &u.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, sql.ErrNoRows
	}
	return u, err
}

// ── Account ───────────────────────────────────────────────────────────────────

func (a *SQLAdapter) CreateAccount(ctx context.Context, acc *goauthdb.Account) (*goauthdb.Account, error) {
	acc.CreatedAt = now()
	acc.UpdatedAt = acc.CreatedAt
	_, err := a.db.ExecContext(ctx,
		fmt.Sprintf(
			`INSERT INTO goauth_accounts
			 (id, user_id, provider, provider_account_id, password_hash,
			  access_token, refresh_token, access_token_expires_at, scope,
			  created_at, updated_at)
			 VALUES (%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s)`,
			a.ph(1), a.ph(2), a.ph(3), a.ph(4), a.ph(5),
			a.ph(6), a.ph(7), a.ph(8), a.ph(9), a.ph(10), a.ph(11),
		),
		acc.ID, acc.UserID, acc.Provider, acc.ProviderAccountID, acc.PasswordHash,
		acc.AccessToken, acc.RefreshToken, acc.AccessTokenExpiresAt, acc.Scope,
		acc.CreatedAt, acc.UpdatedAt,
	)
	return acc, err
}

func (a *SQLAdapter) GetAccountByProvider(ctx context.Context, provider, providerAccountID string) (*goauthdb.Account, error) {
	row := a.db.QueryRowContext(ctx,
		fmt.Sprintf(
			`SELECT id, user_id, provider, provider_account_id, password_hash,
			        access_token, refresh_token, access_token_expires_at, scope,
			        created_at, updated_at
			 FROM goauth_accounts WHERE provider=%s AND provider_account_id=%s`,
			a.ph(1), a.ph(2),
		), provider, providerAccountID,
	)
	return scanAccount(row)
}

func (a *SQLAdapter) GetAccountsByUserID(ctx context.Context, userID string) ([]*goauthdb.Account, error) {
	rows, err := a.db.QueryContext(ctx,
		fmt.Sprintf(
			`SELECT id, user_id, provider, provider_account_id, password_hash,
			        access_token, refresh_token, access_token_expires_at, scope,
			        created_at, updated_at
			 FROM goauth_accounts WHERE user_id=%s`, a.ph(1),
		), userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var accounts []*goauthdb.Account
	for rows.Next() {
		acc := &goauthdb.Account{}
		if err := rows.Scan(
			&acc.ID, &acc.UserID, &acc.Provider, &acc.ProviderAccountID, &acc.PasswordHash,
			&acc.AccessToken, &acc.RefreshToken, &acc.AccessTokenExpiresAt, &acc.Scope,
			&acc.CreatedAt, &acc.UpdatedAt,
		); err != nil {
			return nil, err
		}
		accounts = append(accounts, acc)
	}
	return accounts, rows.Err()
}

func (a *SQLAdapter) UpdateAccount(ctx context.Context, acc *goauthdb.Account) (*goauthdb.Account, error) {
	acc.UpdatedAt = now()
	_, err := a.db.ExecContext(ctx,
		fmt.Sprintf(
			`UPDATE goauth_accounts
			 SET password_hash=%s, access_token=%s, refresh_token=%s,
			     access_token_expires_at=%s, scope=%s, updated_at=%s
			 WHERE id=%s`,
			a.ph(1), a.ph(2), a.ph(3), a.ph(4), a.ph(5), a.ph(6), a.ph(7),
		),
		acc.PasswordHash, acc.AccessToken, acc.RefreshToken,
		acc.AccessTokenExpiresAt, acc.Scope, acc.UpdatedAt, acc.ID,
	)
	return acc, err
}

func (a *SQLAdapter) DeleteAccount(ctx context.Context, id string) error {
	_, err := a.db.ExecContext(ctx,
		fmt.Sprintf(`DELETE FROM goauth_accounts WHERE id=%s`, a.ph(1)), id,
	)
	return err
}

func scanAccount(row *sql.Row) (*goauthdb.Account, error) {
	acc := &goauthdb.Account{}
	err := row.Scan(
		&acc.ID, &acc.UserID, &acc.Provider, &acc.ProviderAccountID, &acc.PasswordHash,
		&acc.AccessToken, &acc.RefreshToken, &acc.AccessTokenExpiresAt, &acc.Scope,
		&acc.CreatedAt, &acc.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, sql.ErrNoRows
	}
	return acc, err
}

// ── Session ───────────────────────────────────────────────────────────────────

func (a *SQLAdapter) CreateSession(ctx context.Context, s *goauthdb.Session) (*goauthdb.Session, error) {
	s.CreatedAt = now()
	s.UpdatedAt = s.CreatedAt
	_, err := a.db.ExecContext(ctx,
		fmt.Sprintf(
			`INSERT INTO goauth_sessions
			 (id, user_id, token, expires_at, ip_address, user_agent, created_at, updated_at)
			 VALUES (%s,%s,%s,%s,%s,%s,%s,%s)`,
			a.ph(1), a.ph(2), a.ph(3), a.ph(4), a.ph(5), a.ph(6), a.ph(7), a.ph(8),
		),
		s.ID, s.UserID, s.Token, s.ExpiresAt, s.IPAddress, s.UserAgent, s.CreatedAt, s.UpdatedAt,
	)
	return s, err
}

func (a *SQLAdapter) GetSessionByToken(ctx context.Context, token string) (*goauthdb.Session, error) {
	row := a.db.QueryRowContext(ctx,
		fmt.Sprintf(
			`SELECT id, user_id, token, expires_at, ip_address, user_agent, created_at, updated_at
			 FROM goauth_sessions WHERE token=%s`, a.ph(1),
		), token,
	)
	return scanSession(row)
}

func (a *SQLAdapter) ListSessionsByUserID(ctx context.Context, userID string) ([]*goauthdb.Session, error) {
	rows, err := a.db.QueryContext(ctx,
		fmt.Sprintf(
			`SELECT id, user_id, token, expires_at, ip_address, user_agent, created_at, updated_at
			 FROM goauth_sessions WHERE user_id=%s ORDER BY created_at DESC`, a.ph(1),
		), userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sessions []*goauthdb.Session
	for rows.Next() {
		s := &goauthdb.Session{}
		if err := rows.Scan(
			&s.ID, &s.UserID, &s.Token, &s.ExpiresAt,
			&s.IPAddress, &s.UserAgent, &s.CreatedAt, &s.UpdatedAt,
		); err != nil {
			return nil, err
		}
		sessions = append(sessions, s)
	}
	return sessions, rows.Err()
}

func (a *SQLAdapter) DeleteSession(ctx context.Context, token string) error {
	_, err := a.db.ExecContext(ctx,
		fmt.Sprintf(`DELETE FROM goauth_sessions WHERE token=%s`, a.ph(1)), token,
	)
	return err
}

func (a *SQLAdapter) DeleteSessionsByUserID(ctx context.Context, userID string) error {
	_, err := a.db.ExecContext(ctx,
		fmt.Sprintf(`DELETE FROM goauth_sessions WHERE user_id=%s`, a.ph(1)), userID,
	)
	return err
}

func scanSession(row *sql.Row) (*goauthdb.Session, error) {
	s := &goauthdb.Session{}
	err := row.Scan(
		&s.ID, &s.UserID, &s.Token, &s.ExpiresAt,
		&s.IPAddress, &s.UserAgent, &s.CreatedAt, &s.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, sql.ErrNoRows
	}
	return s, err
}

// ── Verification ──────────────────────────────────────────────────────────────

func (a *SQLAdapter) CreateVerification(ctx context.Context, v *goauthdb.Verification) (*goauthdb.Verification, error) {
	v.CreatedAt = now()
	_, err := a.db.ExecContext(ctx,
		fmt.Sprintf(
			`INSERT INTO goauth_verifications (id, identifier, token, value, expires_at, created_at)
			 VALUES (%s,%s,%s,%s,%s,%s)`,
			a.ph(1), a.ph(2), a.ph(3), a.ph(4), a.ph(5), a.ph(6),
		),
		v.ID, v.Identifier, v.Token, v.Value, v.ExpiresAt, v.CreatedAt,
	)
	return v, err
}

func (a *SQLAdapter) GetVerificationByToken(ctx context.Context, token string) (*goauthdb.Verification, error) {
	row := a.db.QueryRowContext(ctx,
		fmt.Sprintf(
			`SELECT id, identifier, token, value, expires_at, created_at
			 FROM goauth_verifications WHERE token=%s`, a.ph(1),
		), token,
	)
	v := &goauthdb.Verification{}
	err := row.Scan(&v.ID, &v.Identifier, &v.Token, &v.Value, &v.ExpiresAt, &v.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, sql.ErrNoRows
	}
	return v, err
}

func (a *SQLAdapter) DeleteVerification(ctx context.Context, id string) error {
	_, err := a.db.ExecContext(ctx,
		fmt.Sprintf(`DELETE FROM goauth_verifications WHERE id=%s`, a.ph(1)), id,
	)
	return err
}

func (a *SQLAdapter) DeleteVerificationsByIdentifier(ctx context.Context, identifier string) error {
	_, err := a.db.ExecContext(ctx,
		fmt.Sprintf(`DELETE FROM goauth_verifications WHERE identifier=%s`, a.ph(1)), identifier,
	)
	return err
}
