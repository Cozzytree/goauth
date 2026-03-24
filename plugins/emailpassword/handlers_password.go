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

func (p *Plugin) handleChangePassword(w http.ResponseWriter, r *http.Request) {
	sess, err := p.sessions.Get(r.Context(), r)
	if err != nil {
		jsonError(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var req changePasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, "invalid request body", http.StatusBadRequest)
		return
	}

	user, err := p.db.GetUserByID(r.Context(), sess.UserID)
	if err != nil {
		jsonError(w, "user not found", http.StatusNotFound)
		return
	}

	acc, err := p.db.GetAccountByProvider(r.Context(), "email", user.Email)
	if err != nil || acc.PasswordHash == nil {
		jsonError(w, "no password account found", http.StatusBadRequest)
		return
	}
	if !crypto.VerifyPassword(*acc.PasswordHash, req.CurrentPassword) {
		jsonError(w, "current password is incorrect", http.StatusUnauthorized)
		return
	}

	if err := validate.Password(req.NewPassword, p.cfg.MinPasswordLength, p.cfg.MaxPasswordLength); err != nil {
		jsonError(w, err.Error(), http.StatusBadRequest)
		return
	}

	newHash, err := crypto.HashPassword(req.NewPassword)
	if err != nil {
		jsonError(w, "internal error", http.StatusInternalServerError)
		return
	}

	acc.PasswordHash = &newHash
	if _, err := p.db.UpdateAccount(r.Context(), acc); err != nil {
		jsonError(w, "could not update password", http.StatusInternalServerError)
		return
	}

	if req.RevokeOtherSessions {
		_ = p.sessions.DeleteAllForUser(r.Context(), user.ID)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "password changed"})
}

func (p *Plugin) handleForgotPassword(w http.ResponseWriter, r *http.Request) {
	var req forgotPasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, "invalid request body", http.StatusBadRequest)
		return
	}

	req.Email = strings.ToLower(strings.TrimSpace(req.Email))

	w.Header().Set("Content-Type", "application/json")
	ok := map[string]string{"message": "if that email exists, a reset link has been sent"}

	user, err := p.db.GetUserByEmail(r.Context(), req.Email)
	if err != nil {
		json.NewEncoder(w).Encode(ok)
		return
	}
	if p.cfg.SendPasswordResetEmail == nil {
		json.NewEncoder(w).Encode(ok)
		return
	}

	_ = p.db.DeleteVerificationsByIdentifier(r.Context(), "reset:"+req.Email)

	token, err := crypto.GenerateToken(tokenByteLen)
	if err != nil {
		json.NewEncoder(w).Encode(ok)
		return
	}
	verID, err := crypto.GenerateToken(16)
	if err != nil {
		json.NewEncoder(w).Encode(ok)
		return
	}
	if _, err := p.db.CreateVerification(r.Context(), &db.Verification{
		ID:         verID,
		Identifier: "reset:" + req.Email,
		Token:      token,
		ExpiresAt:  time.Now().Add(passwordResetTTL),
	}); err != nil {
		json.NewEncoder(w).Encode(ok)
		return
	}

	resetURL := p.cfg.BaseURL + p.basePath + "/reset-password?token=" + token
	_ = p.cfg.SendPasswordResetEmail(user, resetURL)

	json.NewEncoder(w).Encode(ok)
}

func (p *Plugin) handleResetPassword(w http.ResponseWriter, r *http.Request) {
	var req resetPasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, "invalid request body", http.StatusBadRequest)
		return
	}

	ver, err := p.db.GetVerificationByToken(r.Context(), req.Token)
	if err != nil {
		jsonError(w, "invalid or expired token", http.StatusBadRequest)
		return
	}
	if time.Now().After(ver.ExpiresAt) {
		_ = p.db.DeleteVerification(r.Context(), ver.ID)
		jsonError(w, "token has expired", http.StatusBadRequest)
		return
	}

	email := strings.TrimPrefix(ver.Identifier, "reset:")

	if err := validate.Password(req.NewPassword, p.cfg.MinPasswordLength, p.cfg.MaxPasswordLength); err != nil {
		jsonError(w, err.Error(), http.StatusBadRequest)
		return
	}

	acc, err := p.db.GetAccountByProvider(r.Context(), "email", email)
	if err != nil {
		jsonError(w, "account not found", http.StatusNotFound)
		return
	}

	newHash, err := crypto.HashPassword(req.NewPassword)
	if err != nil {
		jsonError(w, "internal error", http.StatusInternalServerError)
		return
	}
	acc.PasswordHash = &newHash
	if _, err := p.db.UpdateAccount(r.Context(), acc); err != nil {
		jsonError(w, "could not reset password", http.StatusInternalServerError)
		return
	}

	_ = p.db.DeleteVerification(r.Context(), ver.ID)

	if user, err := p.db.GetUserByEmail(r.Context(), email); err == nil {
		_ = p.sessions.DeleteAllForUser(r.Context(), user.ID)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "password reset; please sign in"})
}
