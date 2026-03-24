// Package postgres provides a goauth db.Adapter backed by PostgreSQL using pgx.
//
// Usage:
//
//	pool, _ := pgxpool.New(ctx, dsn)
//	adapter := postgres.New(pool)
//	adapter.AutoMigrate(ctx)   // create tables once at startup
//
//	auth := goauth.New(goauth.Config{Database: pool, ...})
package postgres

import (
	"context"
	"errors"
	"time"

	goauthdb "github.com/Cozzytree/goauth/db"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PostgresAdapter implements db.Adapter using a pgxpool.Pool.
type PostgresAdapter struct {
	pool *pgxpool.Pool
}

// Compile-time check.
var _ goauthdb.Adapter = (*PostgresAdapter)(nil)

// New returns a PostgresAdapter backed by the given connection pool.
func New(pool *pgxpool.Pool) *PostgresAdapter {
	return &PostgresAdapter{pool: pool}
}

func now() time.Time { return time.Now().UTC() }

// AutoMigrate creates all goauth tables if they do not already exist.
// Call this once at application startup.
func (a *PostgresAdapter) AutoMigrate(ctx context.Context) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS goauth_users (
			id             TEXT        PRIMARY KEY,
			email          TEXT        NOT NULL UNIQUE,
			email_verified BOOLEAN     NOT NULL DEFAULT FALSE,
			name           TEXT        NOT NULL DEFAULT '',
			image          TEXT        NOT NULL DEFAULT '',
			created_at     TIMESTAMPTZ NOT NULL,
			updated_at     TIMESTAMPTZ NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS goauth_accounts (
			id                      TEXT        PRIMARY KEY,
			user_id                 TEXT        NOT NULL REFERENCES goauth_users(id) ON DELETE CASCADE,
			provider                TEXT        NOT NULL,
			provider_account_id     TEXT        NOT NULL,
			password_hash           TEXT,
			access_token            TEXT        NOT NULL DEFAULT '',
			refresh_token           TEXT        NOT NULL DEFAULT '',
			access_token_expires_at TIMESTAMPTZ,
			scope                   TEXT        NOT NULL DEFAULT '',
			created_at              TIMESTAMPTZ NOT NULL,
			updated_at              TIMESTAMPTZ NOT NULL,
			UNIQUE (provider, provider_account_id)
		)`,
		`CREATE TABLE IF NOT EXISTS goauth_sessions (
			id         TEXT        PRIMARY KEY,
			user_id    TEXT        NOT NULL REFERENCES goauth_users(id) ON DELETE CASCADE,
			token      TEXT        NOT NULL UNIQUE,
			expires_at TIMESTAMPTZ NOT NULL,
			ip_address TEXT        NOT NULL DEFAULT '',
			user_agent TEXT        NOT NULL DEFAULT '',
			created_at TIMESTAMPTZ NOT NULL,
			updated_at TIMESTAMPTZ NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS goauth_verifications (
			id         TEXT        PRIMARY KEY,
			identifier TEXT        NOT NULL,
			token      TEXT        NOT NULL UNIQUE,
			value      TEXT        NOT NULL DEFAULT '',
			expires_at TIMESTAMPTZ NOT NULL,
			created_at TIMESTAMPTZ NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS goauth_verifications_identifier_idx
			ON goauth_verifications (identifier)`,
	}
	for _, stmt := range stmts {
		if _, err := a.pool.Exec(ctx, stmt); err != nil {
			return err
		}
	}
	return nil
}

// ── User ──────────────────────────────────────────────────────────────────────

func (a *PostgresAdapter) CreateUser(ctx context.Context, u *goauthdb.User) (*goauthdb.User, error) {
	u.CreatedAt = now()
	u.UpdatedAt = u.CreatedAt
	_, err := a.pool.Exec(ctx,
		`INSERT INTO goauth_users (id, email, email_verified, name, image, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		u.ID, u.Email, u.EmailVerified, u.Name, u.Image, u.CreatedAt, u.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return u, nil
}

func (a *PostgresAdapter) GetUserByID(ctx context.Context, id string) (*goauthdb.User, error) {
	row := a.pool.QueryRow(ctx,
		`SELECT id, email, email_verified, name, image, created_at, updated_at
		 FROM goauth_users WHERE id = $1`, id,
	)
	return scanUser(row)
}

func (a *PostgresAdapter) GetUserByEmail(ctx context.Context, email string) (*goauthdb.User, error) {
	row := a.pool.QueryRow(ctx,
		`SELECT id, email, email_verified, name, image, created_at, updated_at
		 FROM goauth_users WHERE email = $1`, email,
	)
	return scanUser(row)
}

func (a *PostgresAdapter) UpdateUser(ctx context.Context, u *goauthdb.User) (*goauthdb.User, error) {
	u.UpdatedAt = now()
	_, err := a.pool.Exec(ctx,
		`UPDATE goauth_users
		 SET email=$1, email_verified=$2, name=$3, image=$4, updated_at=$5
		 WHERE id=$6`,
		u.Email, u.EmailVerified, u.Name, u.Image, u.UpdatedAt, u.ID,
	)
	if err != nil {
		return nil, err
	}
	return u, nil
}

func (a *PostgresAdapter) DeleteUser(ctx context.Context, id string) error {
	_, err := a.pool.Exec(ctx, `DELETE FROM goauth_users WHERE id=$1`, id)
	return err
}

func scanUser(row pgx.Row) (*goauthdb.User, error) {
	u := &goauthdb.User{}
	err := row.Scan(&u.ID, &u.Email, &u.EmailVerified, &u.Name, &u.Image, &u.CreatedAt, &u.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, pgx.ErrNoRows
	}
	return u, err
}

// ── Account ───────────────────────────────────────────────────────────────────

func (a *PostgresAdapter) CreateAccount(ctx context.Context, acc *goauthdb.Account) (*goauthdb.Account, error) {
	acc.CreatedAt = now()
	acc.UpdatedAt = acc.CreatedAt
	_, err := a.pool.Exec(ctx,
		`INSERT INTO goauth_accounts
		 (id, user_id, provider, provider_account_id, password_hash,
		  access_token, refresh_token, access_token_expires_at, scope,
		  created_at, updated_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`,
		acc.ID, acc.UserID, acc.Provider, acc.ProviderAccountID, acc.PasswordHash,
		acc.AccessToken, acc.RefreshToken, acc.AccessTokenExpiresAt, acc.Scope,
		acc.CreatedAt, acc.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return acc, nil
}

func (a *PostgresAdapter) GetAccountByProvider(ctx context.Context, provider, providerAccountID string) (*goauthdb.Account, error) {
	row := a.pool.QueryRow(ctx,
		`SELECT id, user_id, provider, provider_account_id, password_hash,
		        access_token, refresh_token, access_token_expires_at, scope,
		        created_at, updated_at
		 FROM goauth_accounts
		 WHERE provider=$1 AND provider_account_id=$2`,
		provider, providerAccountID,
	)
	return scanAccount(row)
}

func (a *PostgresAdapter) GetAccountsByUserID(ctx context.Context, userID string) ([]*goauthdb.Account, error) {
	rows, err := a.pool.Query(ctx,
		`SELECT id, user_id, provider, provider_account_id, password_hash,
		        access_token, refresh_token, access_token_expires_at, scope,
		        created_at, updated_at
		 FROM goauth_accounts WHERE user_id=$1`, userID,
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

func (a *PostgresAdapter) UpdateAccount(ctx context.Context, acc *goauthdb.Account) (*goauthdb.Account, error) {
	acc.UpdatedAt = now()
	_, err := a.pool.Exec(ctx,
		`UPDATE goauth_accounts
		 SET provider_account_id=$1, password_hash=$2, access_token=$3, refresh_token=$4,
		     access_token_expires_at=$5, scope=$6, updated_at=$7
		 WHERE id=$8`,
		acc.ProviderAccountID, acc.PasswordHash, acc.AccessToken, acc.RefreshToken,
		acc.AccessTokenExpiresAt, acc.Scope, acc.UpdatedAt, acc.ID,
	)
	if err != nil {
		return nil, err
	}
	return acc, nil
}

func (a *PostgresAdapter) DeleteAccount(ctx context.Context, id string) error {
	_, err := a.pool.Exec(ctx, `DELETE FROM goauth_accounts WHERE id=$1`, id)
	return err
}

func scanAccount(row pgx.Row) (*goauthdb.Account, error) {
	acc := &goauthdb.Account{}
	err := row.Scan(
		&acc.ID, &acc.UserID, &acc.Provider, &acc.ProviderAccountID, &acc.PasswordHash,
		&acc.AccessToken, &acc.RefreshToken, &acc.AccessTokenExpiresAt, &acc.Scope,
		&acc.CreatedAt, &acc.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, pgx.ErrNoRows
	}
	return acc, err
}

// ── Session ───────────────────────────────────────────────────────────────────

func (a *PostgresAdapter) CreateSession(ctx context.Context, s *goauthdb.Session) (*goauthdb.Session, error) {
	s.CreatedAt = now()
	s.UpdatedAt = s.CreatedAt
	_, err := a.pool.Exec(ctx,
		`INSERT INTO goauth_sessions
		 (id, user_id, token, expires_at, ip_address, user_agent, created_at, updated_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
		s.ID, s.UserID, s.Token, s.ExpiresAt, s.IPAddress, s.UserAgent, s.CreatedAt, s.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return s, nil
}

func (a *PostgresAdapter) GetSessionByToken(ctx context.Context, token string) (*goauthdb.Session, error) {
	row := a.pool.QueryRow(ctx,
		`SELECT id, user_id, token, expires_at, ip_address, user_agent, created_at, updated_at
		 FROM goauth_sessions WHERE token=$1`, token,
	)
	return scanSession(row)
}

func (a *PostgresAdapter) ListSessionsByUserID(ctx context.Context, userID string) ([]*goauthdb.Session, error) {
	rows, err := a.pool.Query(ctx,
		`SELECT id, user_id, token, expires_at, ip_address, user_agent, created_at, updated_at
		 FROM goauth_sessions WHERE user_id=$1 ORDER BY created_at DESC`, userID,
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

func (a *PostgresAdapter) DeleteSession(ctx context.Context, token string) error {
	_, err := a.pool.Exec(ctx, `DELETE FROM goauth_sessions WHERE token=$1`, token)
	return err
}

func (a *PostgresAdapter) DeleteSessionsByUserID(ctx context.Context, userID string) error {
	_, err := a.pool.Exec(ctx, `DELETE FROM goauth_sessions WHERE user_id=$1`, userID)
	return err
}

func scanSession(row pgx.Row) (*goauthdb.Session, error) {
	s := &goauthdb.Session{}
	err := row.Scan(
		&s.ID, &s.UserID, &s.Token, &s.ExpiresAt,
		&s.IPAddress, &s.UserAgent, &s.CreatedAt, &s.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, pgx.ErrNoRows
	}
	return s, err
}

// ── Verification ──────────────────────────────────────────────────────────────

func (a *PostgresAdapter) CreateVerification(ctx context.Context, v *goauthdb.Verification) (*goauthdb.Verification, error) {
	v.CreatedAt = now()
	_, err := a.pool.Exec(ctx,
		`INSERT INTO goauth_verifications (id, identifier, token, value, expires_at, created_at)
		 VALUES ($1,$2,$3,$4,$5,$6)`,
		v.ID, v.Identifier, v.Token, v.Value, v.ExpiresAt, v.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return v, nil
}

func (a *PostgresAdapter) GetVerificationByToken(ctx context.Context, token string) (*goauthdb.Verification, error) {
	row := a.pool.QueryRow(ctx,
		`SELECT id, identifier, token, value, expires_at, created_at
		 FROM goauth_verifications WHERE token=$1`, token,
	)
	v := &goauthdb.Verification{}
	err := row.Scan(&v.ID, &v.Identifier, &v.Token, &v.Value, &v.ExpiresAt, &v.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, pgx.ErrNoRows
	}
	return v, err
}

func (a *PostgresAdapter) DeleteVerification(ctx context.Context, id string) error {
	_, err := a.pool.Exec(ctx, `DELETE FROM goauth_verifications WHERE id=$1`, id)
	return err
}

func (a *PostgresAdapter) DeleteVerificationsByIdentifier(ctx context.Context, identifier string) error {
	_, err := a.pool.Exec(ctx, `DELETE FROM goauth_verifications WHERE identifier=$1`, identifier)
	return err
}
