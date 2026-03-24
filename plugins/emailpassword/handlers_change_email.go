package emailpassword

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/Cozzytree/goauth/db"
	"github.com/Cozzytree/goauth/internal/crypto"
	"github.com/Cozzytree/goauth/internal/validate"
)

func (p *Plugin) handleChangeEmail(w http.ResponseWriter, r *http.Request) {
	sess, err := p.sessions.Get(r.Context(), r)
	if err != nil {
		jsonError(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var req changeEmailRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, "invalid request body", http.StatusBadRequest)
		return
	}

	req.NewEmail = strings.ToLower(strings.TrimSpace(req.NewEmail))
	if err := validate.Email(req.NewEmail); err != nil {
		jsonError(w, err.Error(), http.StatusBadRequest)
		return
	}

	user, err := p.db.GetUserByID(r.Context(), sess.UserID)
	if err != nil {
		jsonError(w, "user not found", http.StatusNotFound)
		return
	}
	if user.Email == req.NewEmail {
		jsonError(w, "new email is the same as the current email", http.StatusBadRequest)
		return
	}
	if existing, _ := p.db.GetUserByEmail(r.Context(), req.NewEmail); existing != nil {
		jsonError(w, "email already in use", http.StatusConflict)
		return
	}

	sendFn := p.userCfg.ChangeEmail.SendChangeEmailVerification

	if sendFn != nil {
		_ = p.db.DeleteVerificationsByIdentifier(r.Context(), "email-change:"+user.Email)

		token, err := crypto.GenerateToken(tokenByteLen)
		if err != nil {
			jsonError(w, "internal error", http.StatusInternalServerError)
			return
		}
		verID, err := crypto.GenerateToken(16)
		if err != nil {
			jsonError(w, "internal error", http.StatusInternalServerError)
			return
		}
		if _, err := p.db.CreateVerification(r.Context(), &db.Verification{
			ID:         verID,
			Identifier: "email-change:" + user.Email,
			Token:      token,
			Value:      req.NewEmail,
			ExpiresAt:  time.Now().Add(emailChangeTTL),
		}); err != nil {
			jsonError(w, "internal error", http.StatusInternalServerError)
			return
		}

		verURL := p.cfg.BaseURL + p.basePath + "/verify-email-change?token=" + token
		_ = sendFn(user, req.NewEmail, verURL, token)

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"message": "verification link sent to new email address",
		})
		return
	}

	if err := p.commitEmailChange(r, user, req.NewEmail); err != nil {
		jsonError(w, "could not change email", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"message": "email changed", "user": user})
}

func (p *Plugin) handleVerifyEmailChange(w http.ResponseWriter, r *http.Request) {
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

	currentEmail := strings.TrimPrefix(ver.Identifier, "email-change:")
	newEmail := ver.Value

	user, err := p.db.GetUserByEmail(r.Context(), currentEmail)
	if err != nil {
		jsonError(w, "invalid or expired token", http.StatusBadRequest)
		return
	}

	if err := p.commitEmailChange(r, user, newEmail); err != nil {
		jsonError(w, "could not change email", http.StatusInternalServerError)
		return
	}

	_ = p.db.DeleteVerification(r.Context(), ver.ID)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"message": "email changed", "user": user})
}
