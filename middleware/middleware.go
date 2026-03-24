package middleware

import (
	"context"
	"net/http"

	"github.com/Cozzytree/goauth/db"
	"github.com/Cozzytree/goauth/session"
)

type contextKey string

const sessionKey contextKey = "goauth_session"
const userKey contextKey = "goauth_user"

// SessionProvider is satisfied by *session.Manager.
type SessionProvider interface {
	Get(ctx context.Context, r *http.Request) (*db.Session, error)
}

// UserProvider is satisfied by any db.Adapter.
type UserProvider interface {
	GetUserByID(ctx context.Context, id string) (*db.User, error)
}

// RequireAuth is a middleware that rejects unauthenticated requests with 401.
// On success it stores the *db.Session in the request context.
func RequireAuth(sessions SessionProvider) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			sess, err := sessions.Get(r.Context(), r)
			if err != nil {
				w.Header().Set("Content-Type", "application/json")
				http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
				return
			}
			ctx := context.WithValue(r.Context(), sessionKey, sess)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// LoadUser is a middleware that loads the full *db.User into the context for
// requests that already have a session (e.g. after RequireAuth).
func LoadUser(sessions SessionProvider, users UserProvider) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			sess, err := sessions.Get(r.Context(), r)
			if err != nil {
				next.ServeHTTP(w, r)
				return
			}
			user, err := users.GetUserByID(r.Context(), sess.UserID)
			if err != nil {
				next.ServeHTTP(w, r)
				return
			}
			ctx := context.WithValue(r.Context(), sessionKey, sess)
			ctx = context.WithValue(ctx, userKey, user)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// SessionFromContext retrieves the *db.Session stored by RequireAuth or LoadUser.
func SessionFromContext(ctx context.Context) (*db.Session, bool) {
	s, ok := ctx.Value(sessionKey).(*db.Session)
	return s, ok && s != nil
}

// UserFromContext retrieves the *db.User stored by LoadUser.
func UserFromContext(ctx context.Context) (*db.User, bool) {
	u, ok := ctx.Value(userKey).(*db.User)
	return u, ok && u != nil
}

// Ensure session.Manager satisfies SessionProvider at compile time.
var _ SessionProvider = (*session.Manager)(nil)
