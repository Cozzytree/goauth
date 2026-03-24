package multisession

import (
	"encoding/json"
	"net/http"

	goauth "github.com/Cozzytree/goauth"
	"github.com/Cozzytree/goauth/db"
	"github.com/Cozzytree/goauth/session"
)

type Config struct{}

type Plugin struct {
	cfg      Config
	db       db.Adapter
	sessions *session.Manager
	basePath string
}

func New(cfg Config) *Plugin {
	return &Plugin{cfg: cfg}
}

func (p *Plugin) ID() string { return "multisession" }

func (p *Plugin) Init(ctx *goauth.Context) error {
	p.db = ctx.DB
	p.sessions = ctx.Sessions
	p.basePath = ctx.Config.BasePath
	return nil
}

func (p *Plugin) Routes() map[string]http.HandlerFunc {
	return map[string]http.HandlerFunc{
		"GET /sessions":         p.handleListSessions,
		"GET /sessions/me":      p.handleGetCurrentSession,
		"DELETE /sessions":      p.handleDeleteAllSessions,
		"DELETE /sessions/me":   p.handleDeleteCurrentSession,
		"DELETE /sessions/{id}": p.handleDeleteSession,
	}
}

func (p *Plugin) jsonError(w http.ResponseWriter, message string, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}

type listSessionsResponse struct {
	Sessions []sessionResponse `json:"sessions"`
	Count    int               `json:"count"`
}

type sessionResponse struct {
	ID        string `json:"id"`
	IPAddress string `json:"ipAddress"`
	UserAgent string `json:"userAgent"`
	CreatedAt string `json:"createdAt"`
	ExpiresAt string `json:"expiresAt"`
	IsCurrent bool   `json:"isCurrent"`
}

func (p *Plugin) handleListSessions(w http.ResponseWriter, r *http.Request) {
	sess, err := p.sessions.Get(r.Context(), r)
	if err != nil {
		p.jsonError(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	sessions, err := p.sessions.ListForUser(r.Context(), sess.UserID)
	if err != nil {
		p.jsonError(w, "failed to list sessions", http.StatusInternalServerError)
		return
	}

	response := make([]sessionResponse, 0, len(sessions))
	for _, s := range sessions {
		response = append(response, sessionResponse{
			ID:        s.ID,
			IPAddress: s.IPAddress,
			UserAgent: s.UserAgent,
			CreatedAt: s.CreatedAt.Format("2006-01-02T15:04:05Z"),
			ExpiresAt: s.ExpiresAt.Format("2006-01-02T15:04:05Z"),
			IsCurrent: s.Token == sess.Token,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(listSessionsResponse{
		Sessions: response,
		Count:    len(response),
	})
}

func (p *Plugin) handleGetCurrentSession(w http.ResponseWriter, r *http.Request) {
	sess, err := p.sessions.Get(r.Context(), r)
	if err != nil {
		p.jsonError(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	user, err := p.db.GetUserByID(r.Context(), sess.UserID)
	if err != nil {
		p.jsonError(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"session": sessionResponse{
			ID:        sess.ID,
			IPAddress: sess.IPAddress,
			UserAgent: sess.UserAgent,
			CreatedAt: sess.CreatedAt.Format("2006-01-02T15:04:05Z"),
			ExpiresAt: sess.ExpiresAt.Format("2006-01-02T15:04:05Z"),
			IsCurrent: true,
		},
		"user": user,
	})
}

func (p *Plugin) handleDeleteAllSessions(w http.ResponseWriter, r *http.Request) {
	sess, err := p.sessions.Get(r.Context(), r)
	if err != nil {
		p.jsonError(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	sessions, err := p.sessions.ListForUser(r.Context(), sess.UserID)
	if err != nil {
		p.jsonError(w, "failed to list sessions", http.StatusInternalServerError)
		return
	}

	deleted := 0
	for _, s := range sessions {
		if s.Token != sess.Token {
			if err := p.db.DeleteSession(r.Context(), s.Token); err == nil {
				deleted++
			}
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"message":        "all other sessions deleted",
		"deletedCount":   deleted,
		"currentSession": sess.ID,
	})
}

func (p *Plugin) handleDeleteCurrentSession(w http.ResponseWriter, r *http.Request) {
	sess, err := p.sessions.Get(r.Context(), r)
	if err != nil {
		p.jsonError(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	if err := p.sessions.Delete(r.Context(), w, r); err != nil {
		p.jsonError(w, "failed to delete session", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"message": "signed out from this device",
		"session": map[string]any{
			"id": sess.ID,
		},
	})
}

func (p *Plugin) handleDeleteSession(w http.ResponseWriter, r *http.Request) {
	currentSess, err := p.sessions.Get(r.Context(), r)
	if err != nil {
		p.jsonError(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	sessionID := r.PathValue("id")
	if sessionID == "" {
		p.jsonError(w, "session id is required", http.StatusBadRequest)
		return
	}

	sessions, err := p.sessions.ListForUser(r.Context(), currentSess.UserID)
	if err != nil {
		p.jsonError(w, "failed to list sessions", http.StatusInternalServerError)
		return
	}

	var targetSession *db.Session
	for _, s := range sessions {
		if s.ID == sessionID {
			targetSession = s
			break
		}
	}

	if targetSession == nil {
		p.jsonError(w, "session not found", http.StatusNotFound)
		return
	}

	if targetSession.Token == currentSess.Token {
		p.jsonError(w, "cannot delete current session, use sign-out instead", http.StatusBadRequest)
		return
	}

	if err := p.db.DeleteSession(r.Context(), targetSession.Token); err != nil {
		p.jsonError(w, "failed to delete session", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"message": "session deleted",
		"session": map[string]any{
			"id": targetSession.ID,
		},
	})
}
