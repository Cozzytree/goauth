package emailpassword

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/Cozzytree/goauth/db"
	"github.com/Cozzytree/goauth/internal/crypto"
	"github.com/Cozzytree/goauth/internal/validate"
	"github.com/Cozzytree/goauth/session"
)

func (p *Plugin) handleSignUp(w http.ResponseWriter, r *http.Request) {
	var req signUpRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, "invalid request body", http.StatusBadRequest)
		return
	}

	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	if err := validate.Email(req.Email); err != nil {
		jsonError(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := validate.Password(req.Password, p.cfg.MinPasswordLength, p.cfg.MaxPasswordLength); err != nil {
		jsonError(w, err.Error(), http.StatusBadRequest)
		return
	}
	if existing, _ := p.db.GetUserByEmail(r.Context(), req.Email); existing != nil {
		jsonError(w, "email already in use", http.StatusConflict)
		return
	}

	hash, err := crypto.HashPassword(req.Password)
	if err != nil {
		jsonError(w, "internal error", http.StatusInternalServerError)
		return
	}

	userID, err := crypto.GenerateToken(16)
	if err != nil {
		jsonError(w, "internal error", http.StatusInternalServerError)
		return
	}
	user, err := p.db.CreateUser(r.Context(), &db.User{
		ID:    userID,
		Email: req.Email,
		Name:  req.Name,
	})
	if err != nil {
		jsonError(w, "could not create user", http.StatusInternalServerError)
		return
	}

	accountID, err := crypto.GenerateToken(16)
	if err != nil {
		jsonError(w, "internal error", http.StatusInternalServerError)
		return
	}
	if _, err := p.db.CreateAccount(r.Context(), &db.Account{
		ID:                accountID,
		UserID:            user.ID,
		Provider:          "email",
		ProviderAccountID: req.Email,
		PasswordHash:      &hash,
	}); err != nil {
		jsonError(w, "could not create account", http.StatusInternalServerError)
		return
	}

	if p.evCfg.SendOnSignUp && p.evCfg.SendVerificationEmail != nil {
		_ = p.issueVerificationEmail(r, user)
	}

	if p.evCfg.RequireEmailVerification {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]any{
			"user":    user,
			"message": "verification email sent; please verify your email before signing in",
		})
		return
	}

	sess, err := p.sessions.Create(r.Context(), w, r, user.ID)
	if err != nil {
		jsonError(w, "could not create session", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]any{"user": user, "session": sess})
}

func (p *Plugin) handleSignIn(w http.ResponseWriter, r *http.Request) {
	var req signInRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, "invalid request body", http.StatusBadRequest)
		return
	}

	req.Email = strings.ToLower(strings.TrimSpace(req.Email))

	user, err := p.db.GetUserByEmail(r.Context(), req.Email)
	if err != nil {
		jsonError(w, "invalid email or password", http.StatusUnauthorized)
		return
	}

	acc, err := p.db.GetAccountByProvider(r.Context(), "email", req.Email)
	if err != nil || acc.PasswordHash == nil {
		jsonError(w, "invalid email or password", http.StatusUnauthorized)
		return
	}
	if !crypto.VerifyPassword(*acc.PasswordHash, req.Password) {
		jsonError(w, "invalid email or password", http.StatusUnauthorized)
		return
	}

	if p.evCfg.RequireEmailVerification && !user.EmailVerified {
		if p.evCfg.SendOnSignIn && p.evCfg.SendVerificationEmail != nil {
			_ = p.issueVerificationEmail(r, user)
		}
		jsonError(w, "email not verified; check your inbox", http.StatusForbidden)
		return
	}

	sess, err := p.sessions.Create(r.Context(), w, r, user.ID)
	if err != nil {
		jsonError(w, "could not create session", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]any{"user": user, "session": sess})
}

func (p *Plugin) handleSignOut(w http.ResponseWriter, r *http.Request) {
	if err := p.sessions.Delete(r.Context(), w, r); err != nil {
		if !errors.Is(err, session.ErrNoCookie) {
			jsonError(w, "could not sign out", http.StatusInternalServerError)
			return
		}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "signed out"})
}
