// Package session handles creation, retrieval, and deletion of auth sessions.
// Sessions are stored in the configured database and identified by an opaque
// random token that is delivered to the browser as an HttpOnly cookie.
// Bearer-token auth (Authorization: Bearer <token>) is also supported for
// API / mobile clients that cannot use cookies.
package session

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/Cozzytree/goauth/db"
	"github.com/Cozzytree/goauth/internal/crypto"
)

const (
	DefaultCookieName      = "goauth_session"
	DefaultSessionDuration = 30 * 24 * time.Hour // 30 days
	tokenByteLength        = 32
	sessionCachePrefix     = "session:"
	sessionCacheTTLDefault = 300 // 5 minutes
)

// SecondaryStorage is an optional cache for sessions.
type SecondaryStorage interface {
	Get(key string) (string, bool)
	Set(key, value string, ttl time.Duration)
	Delete(key string)
}

// Manager handles the full session lifecycle.
type Manager struct {
	db             db.Adapter
	cookieName     string
	sessionTTL     time.Duration
	cookieSecure   bool
	cookieHTTPOnly bool
	cookieSameSite http.SameSite
	cookieDomain   string
	cookiePath     string
	secondaryStore SecondaryStorage
	cacheTTL       time.Duration
}

// Config configures the session Manager.
type Config struct {
	DB             db.Adapter
	CookieName     string
	SessionTTL     time.Duration
	CookieSecure   bool
	CookieDomain   string
	CookiePath     string
	CookieSameSite http.SameSite
	SecondaryStore SecondaryStorage
	CacheTTL       time.Duration
}

// NewManager creates a Manager with sensible defaults for any zero-value
// fields in cfg.
func NewManager(cfg Config) *Manager {
	name := cfg.CookieName
	if name == "" {
		name = DefaultCookieName
	}
	ttl := cfg.SessionTTL
	if ttl == 0 {
		ttl = DefaultSessionDuration
	}
	path := cfg.CookiePath
	if path == "" {
		path = "/"
	}
	sameSite := cfg.CookieSameSite
	if sameSite == 0 {
		sameSite = http.SameSiteLaxMode
	}
	cacheTTL := cfg.CacheTTL
	if cacheTTL == 0 {
		cacheTTL = sessionCacheTTLDefault * time.Second
	}
	return &Manager{
		db:             cfg.DB,
		cookieName:     name,
		sessionTTL:     ttl,
		cookieSecure:   cfg.CookieSecure,
		cookieHTTPOnly: true,
		cookieSameSite: sameSite,
		cookieDomain:   cfg.CookieDomain,
		cookiePath:     path,
		secondaryStore: cfg.SecondaryStore,
		cacheTTL:       cacheTTL,
	}
}

// Create generates a new session for userID, persists it, and writes the
// session cookie to the response.
func (m *Manager) Create(ctx context.Context, w http.ResponseWriter, r *http.Request, userID string) (*db.Session, error) {
	token, err := crypto.GenerateToken(tokenByteLength)
	if err != nil {
		return nil, err
	}

	sessionID, err := crypto.GenerateToken(16)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	s := &db.Session{
		ID:        sessionID,
		UserID:    userID,
		Token:     token,
		ExpiresAt: now.Add(m.sessionTTL),
		IPAddress: realIP(r),
		UserAgent: r.UserAgent(),
		CreatedAt: now,
		UpdatedAt: now,
	}

	created, err := m.db.CreateSession(ctx, s)
	if err != nil {
		return nil, err
	}

	m.setCookie(w, token, created.ExpiresAt)
	return created, nil
}

// Get retrieves and validates the session for the incoming request.
// It checks the session cookie first; if absent it falls back to the
// Authorization: Bearer <token> header.
func (m *Manager) Get(ctx context.Context, r *http.Request) (*db.Session, error) {
	token, err := m.tokenFromRequest(r)
	if err != nil {
		return nil, err
	}
	return m.GetByToken(ctx, token)
}

// GetByToken looks up a session by its raw token string and validates expiry.
func (m *Manager) GetByToken(ctx context.Context, token string) (*db.Session, error) {
	// Try cache first if secondary store is configured.
	if m.secondaryStore != nil {
		cacheKey := sessionCachePrefix + token
		if cached, found := m.secondaryStore.Get(cacheKey); found {
			var s db.Session
			if err := json.Unmarshal([]byte(cached), &s); err == nil {
				if time.Now().After(s.ExpiresAt) {
					m.secondaryStore.Delete(cacheKey)
					_ = m.db.DeleteSession(ctx, token)
					return nil, ErrSessionExpired
				}
				return &s, nil
			}
		}
	}

	s, err := m.db.GetSessionByToken(ctx, token)
	if err != nil {
		return nil, err
	}
	if time.Now().After(s.ExpiresAt) {
		if m.secondaryStore != nil {
			m.secondaryStore.Delete(sessionCachePrefix + token)
		}
		_ = m.db.DeleteSession(ctx, token)
		return nil, ErrSessionExpired
	}

	// Cache the session if secondary store is configured.
	if m.secondaryStore != nil {
		if data, err := json.Marshal(s); err == nil {
			cacheKey := sessionCachePrefix + token
			m.secondaryStore.Set(cacheKey, string(data), m.cacheTTL)
		}
	}

	return s, nil
}

// Delete removes the session associated with the request cookie or Bearer
// token and clears the cookie.
func (m *Manager) Delete(ctx context.Context, w http.ResponseWriter, r *http.Request) error {
	token, err := m.tokenFromRequest(r)
	if err != nil {
		return err
	}
	m.clearCookie(w)
	if m.secondaryStore != nil {
		m.secondaryStore.Delete(sessionCachePrefix + token)
	}
	return m.db.DeleteSession(ctx, token)
}

// DeleteAllForUser removes every session for the given user ID.
func (m *Manager) DeleteAllForUser(ctx context.Context, userID string) error {
	if m.secondaryStore == nil {
		return m.db.DeleteSessionsByUserID(ctx, userID)
	}

	sessions, err := m.db.ListSessionsByUserID(ctx, userID)
	if err != nil {
		return err
	}
	if err := m.db.DeleteSessionsByUserID(ctx, userID); err != nil {
		return err
	}
	for _, s := range sessions {
		if s != nil && s.Token != "" {
			m.secondaryStore.Delete(sessionCachePrefix + s.Token)
		}
	}
	return nil
}

// ListForUser returns all sessions belonging to userID.
func (m *Manager) ListForUser(ctx context.Context, userID string) ([]*db.Session, error) {
	return m.db.ListSessionsByUserID(ctx, userID)
}

// CookieName returns the configured cookie name.
func (m *Manager) CookieName() string { return m.cookieName }

// ── private helpers ───────────────────────────────────────────────────────────

// tokenFromRequest extracts the session token from the cookie or the
// Authorization: Bearer header.
func (m *Manager) tokenFromRequest(r *http.Request) (string, error) {
	// 1. Cookie (preferred for browser clients).
	if c, err := r.Cookie(m.cookieName); err == nil && c.Value != "" {
		return c.Value, nil
	}

	// 2. Authorization: Bearer <token> (for API / mobile clients).
	if auth := r.Header.Get("Authorization"); strings.HasPrefix(auth, "Bearer ") {
		token := strings.TrimPrefix(auth, "Bearer ")
		if token != "" {
			return token, nil
		}
	}

	return "", ErrNoCookie
}

func (m *Manager) setCookie(w http.ResponseWriter, token string, expires time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name:     m.cookieName,
		Value:    token,
		Path:     m.cookiePath,
		Domain:   m.cookieDomain,
		Expires:  expires,
		MaxAge:   int(time.Until(expires).Seconds()),
		Secure:   m.cookieSecure,
		HttpOnly: m.cookieHTTPOnly,
		SameSite: m.cookieSameSite,
	})
}

func (m *Manager) clearCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     m.cookieName,
		Value:    "",
		Path:     m.cookiePath,
		Domain:   m.cookieDomain,
		MaxAge:   -1,
		HttpOnly: m.cookieHTTPOnly,
		Secure:   m.cookieSecure,
	})
}

// realIP extracts the client IP, respecting common reverse-proxy headers.
func realIP(r *http.Request) string {
	if ip := r.Header.Get("X-Real-IP"); ip != "" {
		return ip
	}
	if fwd := r.Header.Get("X-Forwarded-For"); fwd != "" {
		// X-Forwarded-For may be a comma-separated list; the leftmost is the client.
		if idx := strings.IndexByte(fwd, ','); idx != -1 {
			return strings.TrimSpace(fwd[:idx])
		}
		return strings.TrimSpace(fwd)
	}
	return r.RemoteAddr
}
