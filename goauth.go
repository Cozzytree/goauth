// Package goauth is a modular, plugin-based authentication library for Go
// HTTP applications, inspired by better-auth.
//
// Quick start:
//
//	auth := goauth.New(goauth.Config{
//	    Database: pool,          // *pgxpool.Pool | *mongo.Client | *sql.DB
//	    BasePath: "/auth",
//	    Plugins: []goauth.Plugin{
//	        emailpassword.New(emailpassword.Config{Enabled: true}),
//	        social.New(social.Config{Providers: []goth.Provider{
//	            google.New(clientID, clientSecret, callbackURL),
//	        }}),
//	    },
//	})
//
//	mux.Handle("/auth/", auth.Handler())
package goauth

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"reflect"
	"strings"

	mongoAdapter "github.com/Cozzytree/goauth/adapters/mongo"
	"github.com/Cozzytree/goauth/adapters/postgres"
	"github.com/Cozzytree/goauth/adapters/sqlcore"
	"github.com/Cozzytree/goauth/db"
	"github.com/Cozzytree/goauth/middleware/cors"
	"github.com/Cozzytree/goauth/middleware/ratelimit"
	"github.com/Cozzytree/goauth/session"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

// Auth is the central object that wires together the database adapter, session
// manager, and all registered plugins.
type Auth struct {
	cfg      Config
	database db.Adapter
	sessions *session.Manager
	plugins  []Plugin
}

// New creates and configures a new Auth instance.
//
// It detects the database backend from the type of Config.Database:
//   - *pgxpool.Pool   → PostgreSQL (pgx)
//   - *mongo.Client   → MongoDB
//   - *sql.DB         → MySQL / SQLite (selected by Config.SQLDialect)
//
// New panics when Config.Database is nil or when a plugin's Init returns an
// error, so configuration mistakes surface immediately at startup.
func New(cfg Config) *Auth {
	if isNilValue(cfg.Database) {
		panic("goauth: Config.Database must not be nil")
	}
	if cfg.BasePath == "" {
		cfg.BasePath = "/auth"
	}

	adapter := detectAdapter(cfg)

	sm := session.NewManager(session.Config{
		DB:             adapter,
		SecondaryStore: cfg.SecondaryStore,
		CookieName:     cfg.Session.CookieName,
		SessionTTL:     cfg.Session.TTL,
		CookieSecure:   cfg.Session.Secure,
		CookieDomain:   cfg.Session.Domain,
		CookieSameSite: cfg.Session.SameSite,
	})

	a := &Auth{
		cfg:      cfg,
		database: adapter,
		sessions: sm,
		plugins:  cfg.Plugins,
	}

	ctx := &Context{
		DB:       adapter,
		Sessions: sm,
		Config:   cfg,
	}

	for _, p := range a.plugins {
		if err := p.Init(ctx); err != nil {
			panic("goauth: plugin " + p.ID() + " failed to initialise: " + err.Error())
		}
	}

	return a
}

// Sessions returns the underlying session.Manager.  Use it in your own
// middleware to retrieve or create sessions outside the auth routes.
func (a *Auth) Sessions() *session.Manager {
	return a.sessions
}

// DB returns the underlying db.Adapter.
func (a *Auth) DB() db.Adapter {
	return a.database
}

// Handler returns an http.Handler that serves all auth routes.
//
// Mount it with a trailing slash so the router strips the prefix correctly:
//
//	mux.Handle("/auth/", auth.Handler())
func (a *Auth) Handler() http.Handler {
	mux := http.NewServeMux()

	// Core route: GET /session returns the current session + user.
	mux.HandleFunc("/session", a.handleGetSession)

	// Collect routes from every plugin.
	for _, p := range a.plugins {
		for path, fn := range p.Routes() {
			mux.HandleFunc(path, fn)
		}
	}

	base := strings.TrimRight(a.cfg.BasePath, "/")
	handler := http.StripPrefix(base, mux)

	// Apply CORS if trusted origins are configured.
	if len(a.cfg.TrustedOrigins) > 0 {
		corsMiddleware := cors.NewCORS(a.cfg.TrustedOrigins)
		handler = corsMiddleware.Middleware(handler)
	}

	// Apply global rate limiting if configured.
	if a.cfg.RateLimit != nil {
		limiter := ratelimit.New(ratelimit.Config{
			Window:         a.cfg.RateLimit.Window,
			Limit:          a.cfg.RateLimit.Limit,
			SecondaryStore: a.cfg.SecondaryStore,
		})
		handler = limiter.Limit(handler)
	}

	return handler
}

// handleGetSession serves GET /session.
// It returns the active session and the associated user as JSON, or 401.
func (a *Auth) handleGetSession(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(map[string]string{"error": "method not allowed"})
		return
	}

	sess, err := a.sessions.Get(r.Context(), r)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "unauthorized"})
		return
	}

	user, err := a.database.GetUserByID(r.Context(), sess.UserID)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "unauthorized"})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"session": sess,
		"user":    user,
	})
}

// ── internal helpers ──────────────────────────────────────────────────────────

// detectAdapter inspects the type of cfg.Database and returns the matching
// db.Adapter.  It panics when the type is not recognised.
func detectAdapter(cfg Config) db.Adapter {
	switch v := cfg.Database.(type) {
	case *pgxpool.Pool:
		return postgres.New(v)
	case *mongo.Client:
		if cfg.MongoDatabase == "" {
			panic("goauth: Config.MongoDatabase must not be empty when Database is *mongo.Client")
		}
		return mongoAdapter.New(v, cfg.MongoDatabase)
	case *sql.DB:
		return sqlcore.New(v, cfg.SQLDialect)
	default:
		panic("goauth: unsupported Database type — pass *pgxpool.Pool, *mongo.Client, or *sql.DB")
	}
}

func isNilValue(v any) bool {
	if v == nil {
		return true
	}
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return rv.IsNil()
	default:
		return false
	}
}
