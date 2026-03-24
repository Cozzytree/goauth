// Demo application that exercises every goauth feature against a real
// PostgreSQL database.
//
// Environment variables:
//
//	DATABASE_URL  postgres DSN  (default: postgres://goauth:goauth@localhost:5432/goauth?sslmode=disable)
//	BASE_URL      public base   (default: http://localhost:8080)
//	PORT          listen port   (default: 8080)
//
// Run:
//
//	docker compose up -d          # start postgres
//	go run .                      # start server
//	./test.sh                     # run the test suite
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/Cozzytree/goauth"
	pgadapter "github.com/Cozzytree/goauth/adapters/postgres"
	"github.com/Cozzytree/goauth/db"
	"github.com/Cozzytree/goauth/middleware"
	"github.com/Cozzytree/goauth/plugins/emailpassword"
	"github.com/Cozzytree/goauth/plugins/multisession"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	dsn := env("DATABASE_URL", "postgres://goauth:goauth@localhost:5432/goauth?sslmode=disable")
	baseURL := env("BASE_URL", "http://localhost:3000")
	port := env("PORT", "3000")

	// ── Connect to PostgreSQL ─────────────────────────────────────────────────
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Fatalf("connect postgres: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("ping postgres: %v", err)
	}
	log.Println("connected to postgres")

	// ── Run migrations ────────────────────────────────────────────────────────
	adapter := pgadapter.New(pool)
	if err := adapter.AutoMigrate(ctx); err != nil {
		log.Fatalf("auto-migrate: %v", err)
	}
	log.Println("migrations ok")

	// ── Dev mailbox ───────────────────────────────────────────────────────────
	// In production you would call a real email provider here.
	// The mailbox exposes GET /dev/last-email so the test script can
	// retrieve tokens without an actual inbox.
	mail := &devMailbox{}

	// ── Build goauth ──────────────────────────────────────────────────────────
	auth := goauth.New(goauth.Config{
		Database: pool,
		BasePath: "/auth",

		TrustedOrigins: []string{"http://localhost:5173"},

		Session: goauth.SessionConfig{
			TTL:    7 * 24 * time.Hour,
			Secure: false, // set true in production (HTTPS)
		},

		// ── Email verification (top-level, like better-auth) ──────────────────
		EmailVerification: goauth.EmailVerificationConfig{
			// Receives the user, the full clickable URL, and the raw token.
			SendVerificationEmail: func(user *db.User, url, token string) error {
				mail.store("verify-email", user.Email, url, token)
				return nil
			},
			SendOnSignUp:                true,  // send automatically after registration
			SendOnSignIn:                false, // don't resend on every sign-in
			RequireEmailVerification:    false, // allow sign-in without verifying
			AutoSignInAfterVerification: true,  // create session after clicking link
			ExpiresIn:                   1 * time.Hour,
		},

		// ── User features (top-level, like better-auth) ───────────────────────
		User: goauth.UserConfig{
			ChangeEmail: goauth.ChangeEmailConfig{
				Enabled: true,
				SendChangeEmailVerification: func(user *db.User, newEmail, url, token string) error {
					mail.store("change-email", newEmail, url, token)
					return nil
				},
			},
			DeleteUser: goauth.DeleteUserConfig{
				Enabled: true,
				BeforeDelete: func(user *db.User) error {
					log.Printf("[BEFORE-DELETE] user=%s email=%s", user.ID, user.Email)
					return nil
				},
				AfterDelete: func(user *db.User) error {
					log.Printf("[AFTER-DELETE]  user=%s email=%s", user.ID, user.Email)
					return nil
				},
			},
			UpdateUser: goauth.UpdateUserConfig{
				BeforeUpdate: func(user *db.User) error {
					log.Printf("[BEFORE-UPDATE] user=%s name=%s", user.ID, user.Name)
					return nil
				},
			},
		},

		Plugins: []goauth.Plugin{
			emailpassword.New(emailpassword.Config{
				MinPasswordLength: 8,
				BaseURL:           baseURL,
				SendPasswordResetEmail: func(user *db.User, url string) error {
					mail.store("reset-password", user.Email, url, "")
					return nil
				},
			}),
			multisession.New(multisession.Config{}),
		},
	})

	// ── HTTP mux ──────────────────────────────────────────────────────────────
	mux := http.NewServeMux()

	// All auth routes live under /auth/
	mux.Handle("/auth/", auth.Handler())

	// Protected route — requires a valid session cookie or Bearer token.
	mux.Handle("/me", middleware.RequireAuth(auth.Sessions())(
		middleware.LoadUser(auth.Sessions(), auth.DB())(
			http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				user, _ := middleware.UserFromContext(r.Context())
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(map[string]any{
					"user": user,
				})
			}),
		),
	))

	// ── Dev-only endpoints (never expose in production) ───────────────────────
	// GET /dev/last-email  – returns the most recently "sent" email so the
	//                        test script can grab verification tokens.
	mux.HandleFunc("GET /dev/last-email", func(w http.ResponseWriter, r *http.Request) {
		e := mail.last()
		if e == nil {
			http.Error(w, `{"error":"no emails sent yet"}`, http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(e)
	})

	// GET /dev/emails  – returns the full mailbox history.
	mux.HandleFunc("GET /dev/emails", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(mail.all())
	})

	// ── Start server ──────────────────────────────────────────────────────────
	addr := ":" + port
	log.Printf("server listening on %s", addr)
	log.Printf("base URL: %s", baseURL)
	printRoutes()
	log.Fatal(http.ListenAndServe(addr, mux))
}

func printRoutes() {
	routes := []string{
		"POST  /auth/sign-up/email",
		"POST  /auth/sign-in/email",
		"POST  /auth/sign-out",
		"GET   /auth/session",
		"POST  /auth/change-password",
		"POST  /auth/forgot-password",
		"POST  /auth/reset-password",
		"POST  /auth/send-verification-email",
		"GET   /auth/verify-email?token=...",
		"POST  /auth/change-email",
		"GET   /auth/verify-email-change?token=...",
		"PATCH /auth/update-user",
		"POST  /auth/delete-account",
		"GET   /auth/sessions           (list all sessions)",
		"GET   /auth/sessions/me        (get current session)",
		"DELETE /auth/sessions          (delete all other sessions)",
		"DELETE /auth/sessions/me       (delete current session)",
		"DELETE /auth/sessions/{id}     (delete specific session)",
		"GET   /me  (protected)",
		"GET   /dev/last-email  (test helper)",
		"GET   /dev/emails      (test helper)",
	}
	log.Println("routes:")
	for _, r := range routes {
		log.Printf("  %s", r)
	}
}

// ── dev mailbox ───────────────────────────────────────────────────────────────

type sentEmail struct {
	Type  string `json:"type"`
	To    string `json:"to"`
	URL   string `json:"url"`
	Token string `json:"token"`
}

type devMailbox struct {
	mu     sync.Mutex
	emails []sentEmail
}

func (m *devMailbox) store(typ, to, url, token string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	e := sentEmail{Type: typ, To: to, URL: url, Token: token}

	// If the token is embedded in the URL, extract it.
	if token == "" && url != "" {
		if t := extractToken(url); t != "" {
			e.Token = t
		}
	}

	m.emails = append(m.emails, e)
	log.Printf("[MAIL] type=%-20s to=%-25s token=%s", typ, to, e.Token)
}

func (m *devMailbox) last() *sentEmail {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.emails) == 0 {
		return nil
	}
	cp := m.emails[len(m.emails)-1]
	return &cp
}

func (m *devMailbox) all() []sentEmail {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]sentEmail, len(m.emails))
	copy(out, m.emails)
	return out
}

// extractToken pulls the ?token= query parameter from a URL string.
func extractToken(rawURL string) string {
	for i := 0; i < len(rawURL); i++ {
		if rawURL[i] == '?' {
			query := rawURL[i+1:]
			for _, part := range splitQuery(query) {
				if len(part) > 6 && part[:6] == "token=" {
					return part[6:]
				}
			}
		}
	}
	return ""
}

func splitQuery(q string) []string {
	var parts []string
	start := 0
	for i := 0; i <= len(q); i++ {
		if i == len(q) || q[i] == '&' {
			parts = append(parts, q[start:i])
			start = i + 1
		}
	}
	return parts
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// Prevent unused import errors if middleware symbols are only used in closures.
var _ = fmt.Sprintf
