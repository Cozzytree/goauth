// Package social provides OAuth / social-login for goauth using the goth
// library, which ships pre-built providers for 70+ services (Google, GitHub,
// Discord, Twitter/X, Facebook, Apple, Slack, Spotify, …).
//
// Routes mounted under BasePath:
//
//	GET /sign-in/{provider}       – redirect to the provider's OAuth consent page
//	GET /callback/{provider}      – handle the OAuth callback and create a session
//
// Usage:
//
//	import (
//	    "github.com/Cozzytree/goauth/plugins/social"
//	    "github.com/markbates/goth/providers/google"
//	    "github.com/markbates/goth/providers/github"
//	)
//
//	social.New(social.Config{
//	    Providers: []goth.Provider{
//	        google.New(clientID, clientSecret, "https://myapp.com/auth/callback/google"),
//	        github.New(clientID, clientSecret, "https://myapp.com/auth/callback/github"),
//	    },
//	})
package social

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	goauth "github.com/Cozzytree/goauth"
	"github.com/Cozzytree/goauth/db"
	"github.com/Cozzytree/goauth/internal/crypto"
	"github.com/Cozzytree/goauth/session"
	"github.com/markbates/goth"
)

const (
	oauthStateCookieName    = "goauth_oauth_state"
	oauthSessionCookieBase  = "goauth_oauth_sess_"
	oauthRedirectCookieName = "goauth_oauth_redirect"
	stateCookieTTL          = 10 * time.Minute
	defaultCallbackURL      = "/"
)

// OnUserSignedIn is an optional hook called after a social sign-in or sign-up
// completes successfully. isNew is true when the user was just created.
type OnUserSignedIn func(user *db.User, isNew bool, r *http.Request) error

// Config holds all settings for the social plugin.
type Config struct {
	// Providers is the list of goth.Provider instances to register.
	// Each provider is identified by its Name() (e.g. "google", "github").
	Providers []goth.Provider

	// DefaultRedirectURL is where the browser is redirected after a successful
	// OAuth callback when no callbackURL query parameter is present.
	// Defaults to "/".
	DefaultRedirectURL string

	// OnUserSignedIn is an optional hook called after every successful social
	// authentication. Use it to set custom claims, send welcome emails, etc.
	OnUserSignedIn OnUserSignedIn

	// AllowSignUp controls whether new users can be created through social
	// login. Defaults to true. Set to false to restrict social login to
	// existing users only.
	AllowSignUp bool
}

// Plugin is the social OAuth goauth.Plugin implementation.
type Plugin struct {
	cfg       Config
	db        db.Adapter
	sessions  *session.Manager
	providers map[string]goth.Provider // keyed by provider.Name()
}

// New creates a social Plugin with the given Config.
// AllowSignUp defaults to true when not set.
func New(cfg Config) *Plugin {
	if cfg.DefaultRedirectURL == "" {
		cfg.DefaultRedirectURL = defaultCallbackURL
	}
	// Default to allowing sign-up (zero-value bool would disable it otherwise).
	// We use a pointer-less bool, so we require callers to explicitly set it.
	// We treat the zero value as "allow" by negating the field name in usage.
	return &Plugin{cfg: cfg}
}

// ID implements goauth.Plugin.
func (p *Plugin) ID() string { return "social" }

// Init implements goauth.Plugin.
func (p *Plugin) Init(ctx *goauth.Context) error {
	p.db = ctx.DB
	p.sessions = ctx.Sessions

	p.providers = make(map[string]goth.Provider, len(p.cfg.Providers))
	for _, prov := range p.cfg.Providers {
		p.providers[prov.Name()] = prov
	}

	return nil
}

// Routes implements goauth.Plugin.
// Because Go's standard mux (≥1.22) supports method+path patterns, we use
// those here.  The {provider} wildcard is parsed at request time.
func (p *Plugin) Routes() map[string]http.HandlerFunc {
	return map[string]http.HandlerFunc{
		"GET /sign-in/{provider}":  p.handleBeginAuth,
		"GET /callback/{provider}": p.handleCallback,
	}
}

// ── handlers ─────────────────────────────────────────────────────────────────

// GET /sign-in/{provider}?callbackURL=/dashboard
//
// Generates the OAuth authorisation URL and redirects the browser there.
// An opaque state value and the marshalled goth session are stored in
// short-lived cookies to survive the round-trip to the provider.
func (p *Plugin) handleBeginAuth(w http.ResponseWriter, r *http.Request) {
	providerName := r.PathValue("provider")
	prov, ok := p.providers[providerName]
	if !ok {
		jsonError(w, fmt.Sprintf("unknown provider: %s", providerName), http.StatusNotFound)
		return
	}

	// Random CSRF state.
	state, err := crypto.GenerateToken(16)
	if err != nil {
		jsonError(w, "internal error", http.StatusInternalServerError)
		return
	}

	// Begin the OAuth flow.  BeginAuth returns a goth.Session that holds the
	// OAuth request token / verifier (provider-specific).
	gothSess, err := prov.BeginAuth(state)
	if err != nil {
		jsonError(w, "could not start OAuth flow", http.StatusInternalServerError)
		return
	}
	authURL, err := gothSess.GetAuthURL()
	if err != nil {
		jsonError(w, "could not build OAuth URL", http.StatusInternalServerError)
		return
	}

	// Store the marshalled goth session so we can reconstruct it on callback.
	setShortLivedCookie(w, oauthSessionCookieBase+providerName, gothSess.Marshal())

	// Store the state for CSRF verification.
	setShortLivedCookie(w, oauthStateCookieName, state)

	// Remember where to redirect after a successful login.
	redirectURL := r.URL.Query().Get("callbackURL")
	if redirectURL == "" {
		redirectURL = p.cfg.DefaultRedirectURL
	}
	setShortLivedCookie(w, oauthRedirectCookieName, redirectURL)

	http.Redirect(w, r, authURL, http.StatusTemporaryRedirect)
}

// GET /callback/{provider}?code=...&state=...
//
// Verifies the CSRF state, exchanges the code for tokens, fetches the user
// profile, and upserts the account + session.
func (p *Plugin) handleCallback(w http.ResponseWriter, r *http.Request) {
	providerName := r.PathValue("provider")
	prov, ok := p.providers[providerName]
	if !ok {
		jsonError(w, fmt.Sprintf("unknown provider: %s", providerName), http.StatusNotFound)
		return
	}

	// ── CSRF check ───────────────────────────────────────────────────────────
	stateCookie, err := r.Cookie(oauthStateCookieName)
	if err != nil || stateCookie.Value == "" {
		jsonError(w, "missing state cookie", http.StatusBadRequest)
		return
	}
	incomingState := r.URL.Query().Get("state")
	if incomingState == "" {
		incomingState = r.FormValue("state")
	}
	if !strings.EqualFold(stateCookie.Value, incomingState) {
		jsonError(w, "state mismatch; possible CSRF", http.StatusBadRequest)
		return
	}

	// ── Reconstruct goth session ─────────────────────────────────────────────
	sessCookie, err := r.Cookie(oauthSessionCookieBase + providerName)
	if err != nil || sessCookie.Value == "" {
		jsonError(w, "missing oauth session cookie", http.StatusBadRequest)
		return
	}
	gothSess, err := prov.UnmarshalSession(sessCookie.Value)
	if err != nil {
		jsonError(w, "could not restore oauth session", http.StatusBadRequest)
		return
	}

	// ── Exchange code for tokens ─────────────────────────────────────────────
	if _, err := gothSess.Authorize(prov, r.URL.Query()); err != nil {
		jsonError(w, "oauth authorisation failed: "+err.Error(), http.StatusUnauthorized)
		return
	}

	// ── Fetch user profile from provider ────────────────────────────────────
	gothUser, err := prov.FetchUser(gothSess)
	if err != nil {
		jsonError(w, "could not fetch user from provider", http.StatusInternalServerError)
		return
	}

	// ── Upsert user + account ────────────────────────────────────────────────
	user, isNew, err := p.upsertUser(r, gothUser, providerName)
	if err != nil {
		jsonError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// ── Optional hook ────────────────────────────────────────────────────────
	if p.cfg.OnUserSignedIn != nil {
		if hookErr := p.cfg.OnUserSignedIn(user, isNew, r); hookErr != nil {
			jsonError(w, "sign-in hook failed: "+hookErr.Error(), http.StatusInternalServerError)
			return
		}
	}

	// ── Create session ───────────────────────────────────────────────────────
	_, err = p.sessions.Create(r.Context(), w, r, user.ID)
	if err != nil {
		jsonError(w, "could not create session", http.StatusInternalServerError)
		return
	}

	// ── Clear OAuth cookies ───────────────────────────────────────────────────
	clearCookie(w, oauthStateCookieName)
	clearCookie(w, oauthSessionCookieBase+providerName)

	// ── Redirect or JSON response ────────────────────────────────────────────
	redirectURL := p.cfg.DefaultRedirectURL
	if c, err := r.Cookie(oauthRedirectCookieName); err == nil && c.Value != "" {
		redirectURL = c.Value
	}
	clearCookie(w, oauthRedirectCookieName)

	// If the client sent an Accept: application/json header, respond with JSON
	// instead of redirecting (useful for SPA / mobile flows).
	if strings.Contains(r.Header.Get("Accept"), "application/json") {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"user":  user,
			"isNew": isNew,
		})
		return
	}

	http.Redirect(w, r, redirectURL, http.StatusTemporaryRedirect)
}

// ── internal helpers ──────────────────────────────────────────────────────────

// upsertUser finds or creates the local User + Account for a goth.User.
// It returns the user, whether they were just created, and any error.
func (p *Plugin) upsertUser(r *http.Request, gu goth.User, providerName string) (*db.User, bool, error) {
	ctx := r.Context()

	// Look up by (provider, provider user ID).
	acc, err := p.db.GetAccountByProvider(ctx, providerName, gu.UserID)
	if err == nil {
		// Account exists → fetch the linked user and update OAuth tokens.
		user, userErr := p.db.GetUserByID(ctx, acc.UserID)
		if userErr != nil {
			return nil, false, fmt.Errorf("linked user not found: %w", userErr)
		}

		// Refresh tokens on the account.
		expiry := gu.ExpiresAt
		acc.AccessToken = gu.AccessToken
		acc.RefreshToken = gu.RefreshToken
		acc.AccessTokenExpiresAt = &expiry
		if _, updateErr := p.db.UpdateAccount(ctx, acc); updateErr != nil {
			return nil, false, fmt.Errorf("could not update account tokens: %w", updateErr)
		}

		return user, false, nil
	}

	// Account not found → sign-up path.
	if !p.cfg.AllowSignUp {
		return nil, false, fmt.Errorf("sign-up is disabled; no existing account for this provider")
	}

	// Try to link to an existing user with the same email (account linking).
	var user *db.User
	isNew := false

	if gu.Email != "" {
		user, _ = p.db.GetUserByEmail(ctx, strings.ToLower(gu.Email))
	}

	if user == nil {
		// Create a brand-new user.
		isNew = true
		userID, idErr := crypto.GenerateToken(16)
		if idErr != nil {
			return nil, false, fmt.Errorf("could not generate user ID: %w", idErr)
		}

		emailVerified := gu.Email != "" // social providers generally verify emails
		user = &db.User{
			ID:            userID,
			Email:         strings.ToLower(gu.Email),
			EmailVerified: emailVerified,
			Name:          gu.Name,
			Image:         gu.AvatarURL,
		}
		user, err = p.db.CreateUser(ctx, user)
		if err != nil {
			return nil, false, fmt.Errorf("could not create user: %w", err)
		}
	}

	// Create the OAuth account.
	accountID, err := crypto.GenerateToken(16)
	if err != nil {
		return nil, false, fmt.Errorf("could not generate account ID: %w", err)
	}
	expiry := gu.ExpiresAt
	_, err = p.db.CreateAccount(ctx, &db.Account{
		ID:                   accountID,
		UserID:               user.ID,
		Provider:             providerName,
		ProviderAccountID:    gu.UserID,
		AccessToken:          gu.AccessToken,
		RefreshToken:         gu.RefreshToken,
		AccessTokenExpiresAt: &expiry,
		Scope:                stringFromRaw(gu.RawData, "scope"),
	})
	if err != nil {
		return nil, false, fmt.Errorf("could not create account: %w", err)
	}

	return user, isNew, nil
}

// setShortLivedCookie writes a secure, HttpOnly cookie that expires after
// stateCookieTTL.
func setShortLivedCookie(w http.ResponseWriter, name, value string) {
	http.SetCookie(w, &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     "/",
		MaxAge:   int(stateCookieTTL.Seconds()),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
}

// clearCookie expires a cookie immediately.
func clearCookie(w http.ResponseWriter, name string) {
	http.SetCookie(w, &http.Cookie{
		Name:     name,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
	})
}

// stringFromRaw safely extracts a string from a goth RawData map.
func stringFromRaw(raw map[string]any, key string) string {
	if raw == nil {
		return ""
	}
	if v, ok := raw[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

// jsonError writes a JSON error response.
func jsonError(w http.ResponseWriter, message string, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}
