# GoAuth — Architecture

> A modular, plugin-based authentication library for Go, inspired by [better-auth](https://better-auth.com).

---

## Table of Contents

1. [Design Goals](#design-goals)
2. [Directory Map](#directory-map)
3. [Core Concepts](#core-concepts)
   - [Auth struct](#auth-struct)
   - [Plugin interface](#plugin-interface)
   - [Context](#context)
4. [Data Layer](#data-layer)
   - [Models](#models)
   - [Adapter interface](#adapter-interface)
5. [Database Adapters](#database-adapters)
6. [Session Management](#session-management)
7. [Plugins](#plugins)
   - [emailpassword](#emailpassword-plugin)
   - [social](#social-plugin)
8. [Middleware](#middleware)
9. [Internal Packages](#internal-packages)
10. [Error Handling](#error-handling)
11. [Request / Response Contract](#request--response-contract)
12. [Adding a New Plugin](#adding-a-new-plugin)
13. [Adding a New Adapter](#adding-a-new-adapter)

---

## Design Goals

| Goal | How it is achieved |
|---|---|
| **Explicit** | Nothing is inferred from global state. Every option must be wired in `Config`. |
| **Pluggable** | Auth methods (email/password, OAuth) are plugins, not built-ins. |
| **Testable** | Every external dependency is behind an interface (`db.Adapter`, `Plugin`). |
| **Readable** | One responsibility per package. No magic, no init() side effects. |
| **Database-agnostic** | The same interface works across PostgreSQL, MongoDB, MySQL, and SQLite. |

---

## Directory Map

```
goauth/
│
├── goauth.go               ← Auth struct, New(), Handler(), DB(), Sessions()
├── plugin.go               ← Plugin interface + Context struct
├── config.go               ← Config, SessionConfig
├── errors.go               ← Sentinel errors + AuthError
│
├── db/
│   ├── models.go           ← User, Account, Session, Verification
│   └── adapter.go          ← db.Adapter interface (all DB operations)
│
├── session/
│   ├── session.go          ← Manager: Create, Get, Delete, List
│   └── errors.go           ← ErrNoCookie, ErrSessionExpired
│
├── plugins/
│   ├── emailpassword/
│   │   └── plugin.go       ← Email + password auth (8 routes)
│   └── social/
│       └── plugin.go       ← OAuth via goth (2 routes, 70+ providers)
│
├── adapters/
│   ├── postgres/adapter.go ← pgx/v5 implementation
│   ├── mongo/adapter.go    ← mongo-driver/v2 implementation
│   ├── sqlcore/adapter.go  ← shared database/sql implementation
│   ├── mysql/adapter.go    ← thin wrapper: sqlcore + MySQL dialect
│   └── sqlite/adapter.go   ← thin wrapper: sqlcore + SQLite dialect
│
├── middleware/
│   └── middleware.go       ← RequireAuth, LoadUser, context helpers
│
├── internal/
│   ├── crypto/crypto.go    ← HashPassword, VerifyPassword, GenerateToken
│   └── validate/validate.go← Email, Password validators
│
└── examples/
    └── basic/main.go       ← Full example with in-memory adapter
```

---

## Core Concepts

### Auth struct

`goauth.go` is the entry point. `New(Config)` does three things:

1. **Detects the database backend** from the type of `Config.Database` and instantiates the correct adapter.
2. **Creates the session manager** from `Config.Session`.
3. **Calls `Plugin.Init(ctx)`** on every plugin in `Config.Plugins`, passing a shared `*Context`.

```
Config.Database (*pgxpool.Pool | *mongo.Client | *sql.DB)
        │
        ▼
    detectAdapter()          ← returns db.Adapter
        │
        ▼
    session.NewManager()     ← wraps db.Adapter
        │
        ▼
    for each Plugin:
        Plugin.Init(*Context)
```

`Handler()` builds a fresh `http.ServeMux`, registers the core `GET /session` route, then iterates plugins calling `Plugin.Routes()` to collect and register every route. Finally it wraps the mux with `http.StripPrefix(basePath)`.

```
Auth.Handler()
  └─ mux.HandleFunc("GET /session", ...)
  └─ for each plugin:
       for each (path, fn) in plugin.Routes():
           mux.HandleFunc(path, fn)
  └─ return http.StripPrefix(basePath, mux)
```

### Plugin interface

Defined in `plugin.go`:

```go
type Plugin interface {
    ID()     string                         // unique name, e.g. "emailpassword"
    Init(ctx *Context) error                // called once by New()
    Routes() map[string]http.HandlerFunc    // path → handler
}
```

Route keys use Go 1.22 method+path syntax: `"POST /sign-in/email"`, `"GET /callback/{provider}"`.

Plugins are **self-contained**: they store what they need from `*Context` during `Init` and serve requests from their own handlers. They never call back into `Auth`.

### Context

Also in `plugin.go`:

```go
type Context struct {
    DB       db.Adapter       // database operations
    Sessions *session.Manager // session create/get/delete
    Config   Config           // top-level config (for BasePath, etc.)
}
```

This is the **only** thing passed between the core and plugins. Plugins must not import the root `goauth` package to avoid import cycles — they receive everything they need through `*Context`.

---

## Data Layer

### Models

`db/models.go` defines four structs. All IDs are plain `string` (hex-encoded random tokens).

#### User
```
ID, Email, EmailVerified, Name, Image, CreatedAt, UpdatedAt
```
Canonical identity record. One per person, regardless of how many ways they authenticate.

#### Account
```
ID, UserID, Provider, ProviderAccountID
PasswordHash (*string)          ← non-nil only for provider="email"
AccessToken, RefreshToken       ← OAuth tokens
AccessTokenExpiresAt (*time.Time)
Scope                           ← space-separated OAuth scopes
CreatedAt, UpdatedAt
```
Links a User to one authentication method. A user can have multiple accounts (e.g. email + Google + GitHub). `Provider` is a string like `"email"`, `"google"`, `"github"`.

#### Session
```
ID, UserID, Token (random hex), ExpiresAt
IPAddress, UserAgent
CreatedAt, UpdatedAt
```
One row per active login. The `Token` is what is stored in the browser cookie (or Bearer token).

#### Verification
```
ID, Identifier (email), Token (random hex), ExpiresAt, CreatedAt
```
Short-lived record used for email verification links and password-reset links. Deleted immediately after use.

### Adapter interface

`db/adapter.go` is the **only** thing the core and plugins depend on from the database layer.

```
User:         CreateUser, GetUserByID, GetUserByEmail, UpdateUser, DeleteUser
Account:      CreateAccount, GetAccountByProvider, GetAccountsByUserID,
              UpdateAccount, DeleteAccount
Session:      CreateSession, GetSessionByToken, ListSessionsByUserID,
              DeleteSession, DeleteSessionsByUserID
Verification: CreateVerification, GetVerificationByToken,
              DeleteVerification, DeleteVerificationsByIdentifier
```

All methods receive `context.Context` as the first argument. "Not found" is signalled by a sentinel error from the underlying driver (`pgx.ErrNoRows`, `mongo.ErrNoDocuments`, `sql.ErrNoRows`) — not by returning `nil, nil`.

---

## Database Adapters

Every adapter implements `db.Adapter` and adds an `AutoMigrate` / `EnsureIndexes` method for schema setup.

| Package | Backend | How to create |
|---|---|---|
| `adapters/postgres` | PostgreSQL (pgx/v5) | `postgres.New(pool)` |
| `adapters/mongo` | MongoDB | `mongo.New(client, dbName)` |
| `adapters/mysql` | MySQL / MariaDB | `mysql.New(sqlDB)` |
| `adapters/sqlite` | SQLite | `sqlite.New(sqlDB)` |
| `adapters/sqlcore` | shared sql.DB base | not used directly |

`mysql` and `sqlite` are thin wrappers that call `sqlcore.New(db, dialect)` with the correct `Dialect` constant. All SQL logic lives in `sqlcore`.

### Schema (SQL)

Four tables, all prefixed with `goauth_` to avoid collisions:

```
goauth_users         id, email, email_verified, name, image, ...
goauth_accounts      id, user_id→users, provider, provider_account_id,
                     password_hash, access_token, refresh_token,
                     access_token_expires_at, scope, ...
goauth_sessions      id, user_id→users, token, expires_at, ip_address, user_agent, ...
goauth_verifications id, identifier, token, expires_at, created_at
```

Indexes: `goauth_users.email` (unique), `goauth_accounts.(provider, provider_account_id)` (unique), `goauth_sessions.token` (unique), `goauth_verifications.token` (unique), `goauth_verifications.identifier`.

---

## Session Management

`session/Manager` wraps `db.Adapter` and handles the full session lifecycle.

**Token generation**: 32 bytes of `crypto/rand` → hex-encoded (64-char string).

**Cookie**: `HttpOnly`, `SameSite=Lax` by default. Name defaults to `goauth_session`.

**Token extraction order** (in `tokenFromRequest`):
1. Session cookie — preferred for browser clients.
2. `Authorization: Bearer <token>` header — for API / mobile clients.

**Key methods**:
```
Create(ctx, w, r, userID)     → generates token, inserts Session, sets cookie
Get(ctx, r)                   → reads token from request, validates expiry
GetByToken(ctx, token)        → direct lookup + expiry check
Delete(ctx, w, r)             → removes session, clears cookie
DeleteAllForUser(ctx, userID) → signs out all sessions for a user
ListForUser(ctx, userID)      → returns all sessions (for "active devices" UI)
```

Expired sessions are lazily deleted on read (`GetByToken`).

---

## Plugins

### emailpassword plugin

`plugins/emailpassword/plugin.go`

**Config**:
```go
emailpassword.Config{
    MinPasswordLength:        8,        // default
    MaxPasswordLength:        128,      // default
    RequireEmailVerification: false,
    SendVerificationEmail:    func(user *db.User, url string) error { ... },
    SendPasswordResetEmail:   func(user *db.User, url string) error { ... },
    BaseURL:                  "https://myapp.com",
}
```

**Routes**:

| Method | Path | Auth required | Description |
|--------|------|:---:|---|
| POST | `/sign-up/email` | — | Create user + account, optional verification email, create session |
| POST | `/sign-in/email` | — | Verify password, optionally check `EmailVerified`, create session |
| POST | `/sign-out` | — | Delete current session, clear cookie |
| POST | `/change-password` | session | Verify current password, bcrypt new password, update Account |
| POST | `/forgot-password` | — | Create Verification record, fire `SendPasswordResetEmail` |
| POST | `/reset-password` | — | Validate token, update password, invalidate all sessions |
| POST | `/send-verification-email` | — | Create Verification record, fire `SendVerificationEmail` |
| GET | `/verify-email?token=` | — | Validate token, set `User.EmailVerified = true` |

**Sign-up flow**:
```
validate email + password
→ check duplicate email (GetUserByEmail)
→ bcrypt password
→ CreateUser (ID = random hex)
→ CreateAccount (provider="email", passwordHash=hash)
→ optionally: CreateVerification + SendVerificationEmail
→ if RequireEmailVerification: return 201, no session
→ else: CreateSession, set cookie, return 201
```

**Password-reset flow**:
```
POST /forgot-password {email}
→ GetUserByEmail (silently skip if not found)
→ DeleteVerificationsByIdentifier (clean up old tokens)
→ CreateVerification (TTL=1h)
→ SendPasswordResetEmail(user, url)
→ always respond 200 (prevents email enumeration)

POST /reset-password {token, newPassword}
→ GetVerificationByToken → check expiry
→ validate new password
→ GetAccountByProvider("email", identifier)
→ HashPassword → UpdateAccount
→ DeleteVerification
→ DeleteSessionsByUserID (force re-login everywhere)
```

### social plugin

`plugins/social/plugin.go`

Uses [goth](https://github.com/markbates/goth) which provides pre-built OAuth clients for 70+ providers (Google, GitHub, Discord, Twitter/X, Facebook, Apple, Slack, Spotify, LinkedIn, …).

**Config**:
```go
social.Config{
    Providers: []goth.Provider{
        google.New(clientID, clientSecret, "https://myapp.com/auth/callback/google"),
        github.New(clientID, clientSecret, "https://myapp.com/auth/callback/github"),
    },
    DefaultRedirectURL: "/dashboard",
    AllowSignUp:        true,
    OnUserSignedIn: func(user *db.User, isNew bool, r *http.Request) error { ... },
}
```

**Routes**:

| Method | Path | Description |
|--------|------|---|
| GET | `/sign-in/{provider}` | Begin OAuth: generate state, store cookies, redirect to provider |
| GET | `/callback/{provider}` | OAuth callback: verify state, exchange code, upsert user, create session |

**State management** (CSRF protection, no server-side store needed):

Three short-lived cookies (10 min TTL, `HttpOnly`, `SameSite=Lax`):
- `goauth_oauth_state` — random nonce, verified against `?state=` on callback
- `goauth_oauth_sess_{provider}` — goth session marshalled to string (holds request token / verifier)
- `goauth_oauth_redirect` — where to redirect after success

**Callback / upsert flow**:
```
verify state cookie == ?state param
→ UnmarshalSession (goth) from cookie
→ session.Authorize(provider, queryParams) → exchanges code for tokens
→ provider.FetchUser(session) → goth.User{UserID, Email, Name, AvatarURL, ...}
→ GetAccountByProvider(providerName, goth.UserID)
    hit  → UpdateAccount (refresh tokens) → GetUserByID
    miss → GetUserByEmail (account linking by email)
         → if still miss + AllowSignUp: CreateUser + CreateAccount
         → if AllowSignUp=false: return error
→ OnUserSignedIn hook (optional)
→ CreateSession, set cookie
→ clear OAuth cookies
→ redirect to callbackURL (or JSON if Accept: application/json)
```

---

## Middleware

`middleware/middleware.go`

Both middleware functions accept interfaces so they are easy to mock in tests.

```go
// Rejects unauthenticated requests with 401.
// Stores *db.Session in context on success.
middleware.RequireAuth(auth.Sessions())(nextHandler)

// Loads User into context for already-authenticated requests.
// Passes through unauthenticated requests without rejecting them.
middleware.LoadUser(auth.Sessions(), auth.DB())(nextHandler)
```

**Context helpers**:
```go
sess, ok := middleware.SessionFromContext(r.Context())
user, ok := middleware.UserFromContext(r.Context())
```

**Typical usage**:
```go
mux.Handle("/dashboard", middleware.LoadUser(sessions, db)(dashboardHandler))
mux.Handle("/settings", middleware.RequireAuth(sessions)(settingsHandler))
```

---

## Internal Packages

Neither package is part of the public API. They are only imported by other goauth packages.

### `internal/crypto`

```go
HashPassword(password string) (string, error)
    // bcrypt with DefaultCost

VerifyPassword(hash, password string) bool
    // bcrypt.CompareHashAndPassword

GenerateToken(byteLength int) (string, error)
    // crypto/rand → hex string; length=32 → 64-char token
```

### `internal/validate`

```go
Email(email string) error
    // regex: ^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$

Password(password string, minLength, maxLength int) error
    // pass maxLength ≤ 0 to skip upper bound
```

---

## Error Handling

**Sentinel errors** in `errors.go`:
```
ErrUserNotFound, ErrUserAlreadyExists, ErrInvalidCredentials,
ErrInvalidToken, ErrSessionExpired, ErrSessionNotFound,
ErrUnauthorized, ErrBadRequest
```

**`AuthError`** carries an HTTP status code and a client-safe message:
```go
type AuthError struct {
    Code    int    // HTTP status
    Message string // safe to send to clients
    Err     error  // underlying sentinel error
}
```

Pre-built HTTP errors: `ErrHTTPUnauthorized`, `ErrHTTPInvalidCredentials`, `ErrHTTPUserAlreadyExists`, `ErrHTTPBadRequest`, `ErrHTTPSessionExpired`.

Plugin handlers write JSON error responses directly:
```json
{"error": "invalid email or password"}
```

---

## Request / Response Contract

All plugin endpoints speak **JSON** (`Content-Type: application/json`).

### Sign-up / sign-in response (success)
```json
{
  "user":    { "id": "...", "email": "...", "name": "...", "emailVerified": false, ... },
  "session": { "id": "...", "token": "...", "expiresAt": "...", ... }
}
```

### Session endpoint (`GET /auth/session`)
```json
{
  "user":    { ... },
  "session": { ... }
}
```

### Error response
```json
{ "error": "human-readable message" }
```

### Social callback
- **Browser clients**: HTTP 307 redirect to `callbackURL`.
- **API clients** (`Accept: application/json`): returns `{"user": {...}, "isNew": true}`.

---

## Adding a New Plugin

1. Create a package under `plugins/myplugin/`.
2. Implement the `goauth.Plugin` interface:

```go
package myplugin

import (
    "net/http"
    goauth "github.com/Cozzytree/goauth"
)

type Plugin struct {
    cfg      Config
    db       db.Adapter       // stored from Init
    sessions *session.Manager // stored from Init
}

func New(cfg Config) *Plugin { return &Plugin{cfg: cfg} }

func (p *Plugin) ID() string { return "myplugin" }

func (p *Plugin) Init(ctx *goauth.Context) error {
    p.db = ctx.DB
    p.sessions = ctx.Sessions
    return nil
}

func (p *Plugin) Routes() map[string]http.HandlerFunc {
    return map[string]http.HandlerFunc{
        "POST /my-action": p.handleMyAction,
    }
}
```

3. Register it in `Config.Plugins`:
```go
goauth.New(goauth.Config{
    Plugins: []goauth.Plugin{
        myplugin.New(myplugin.Config{...}),
    },
})
```

Plugins that need database schema changes should document the required tables/indexes; there is currently no automatic schema migration for third-party plugins.

---

## Adding a New Adapter

1. Create a package under `adapters/mydb/`.
2. Implement every method on `db.Adapter` (the compiler enforces this with a `var _ db.Adapter = (*MyAdapter)(nil)` check).
3. Add an `AutoMigrate` or `EnsureIndexes` method that creates the four `goauth_*` tables/collections.
4. Handle "not found" by returning the driver's sentinel error (e.g. `sql.ErrNoRows`) so callers can use `errors.Is`.

The adapter is passed to `goauth.New` via `Config.Database`. If goauth's type-switch in `detectAdapter()` does not recognise the type, add a case there, or accept a pre-built `db.Adapter` directly (extend `Config.Database any` check).
