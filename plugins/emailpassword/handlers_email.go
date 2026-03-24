package emailpassword

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

func (p *Plugin) handleSendVerificationEmail(w http.ResponseWriter, r *http.Request) {
	if p.evCfg.SendVerificationEmail == nil {
		jsonError(w, "email verification not configured", http.StatusBadRequest)
		return
	}

	var email string
	if sess, err := p.sessions.Get(r.Context(), r); err == nil {
		if user, err := p.db.GetUserByID(r.Context(), sess.UserID); err == nil {
			email = user.Email
		}
	}
	if email == "" {
		var body struct {
			Email string `json:"email"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err == nil {
			email = strings.ToLower(strings.TrimSpace(body.Email))
		}
	}

	w.Header().Set("Content-Type", "application/json")
	ok := map[string]string{"message": "if that email exists, a verification link has been sent"}

	if email == "" {
		json.NewEncoder(w).Encode(ok)
		return
	}

	user, err := p.db.GetUserByEmail(r.Context(), email)
	if err != nil {
		json.NewEncoder(w).Encode(ok)
		return
	}

	_ = p.issueVerificationEmail(r, user)
	json.NewEncoder(w).Encode(ok)
}

func (p *Plugin) handleVerifyEmail(w http.ResponseWriter, r *http.Request) {
	token := r.URL.Query().Get("token")
	if token == "" {
		jsonError(w, "missing token", http.StatusBadRequest)
		return
	}

	ver, err := p.db.GetVerificationByToken(r.Context(), token)
	if err != nil {
		jsonError(w, "invalid or expired token", http.StatusBadRequest)
		return
	}
	if time.Now().After(ver.ExpiresAt) {
		_ = p.db.DeleteVerification(r.Context(), ver.ID)
		jsonError(w, "token has expired", http.StatusBadRequest)
		return
	}

	email := strings.TrimPrefix(ver.Identifier, "verify:")

	user, err := p.db.GetUserByEmail(r.Context(), email)
	if err != nil {
		jsonError(w, "user not found", http.StatusNotFound)
		return
	}

	user.EmailVerified = true
	if _, err := p.db.UpdateUser(r.Context(), user); err != nil {
		jsonError(w, "could not verify email", http.StatusInternalServerError)
		return
	}

	_ = p.db.DeleteVerification(r.Context(), ver.ID)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if p.evCfg.AutoSignInAfterVerification {
		sess, err := p.sessions.Create(r.Context(), w, r, user.ID)
		if err == nil {
			json.NewEncoder(w).Encode(map[string]any{
				"message": "email verified",
				"user":    user,
				"session": sess,
			})
			return
		}
	}

	json.NewEncoder(w).Encode(map[string]any{"message": "email verified", "user": user})
}
