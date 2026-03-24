package emailpassword

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/Cozzytree/goauth/db"
	"github.com/Cozzytree/goauth/internal/crypto"
)

func (p *Plugin) issueVerificationEmail(r *http.Request, user *db.User) error {
	ctx := r.Context()

	_ = p.db.DeleteVerificationsByIdentifier(ctx, "verify:"+user.Email)

	token, err := crypto.GenerateToken(tokenByteLen)
	if err != nil {
		return err
	}
	verID, err := crypto.GenerateToken(16)
	if err != nil {
		return err
	}
	if _, err := p.db.CreateVerification(ctx, &db.Verification{
		ID:         verID,
		Identifier: "verify:" + user.Email,
		Token:      token,
		ExpiresAt:  time.Now().Add(p.evCfg.ExpiresIn),
	}); err != nil {
		return err
	}

	url := p.cfg.BaseURL + p.basePath + "/verify-email?token=" + token
	return p.evCfg.SendVerificationEmail(user, url, token)
}

func (p *Plugin) commitEmailChange(r *http.Request, user *db.User, newEmail string) error {
	ctx := r.Context()

	oldEmail := user.Email

	acc, err := p.db.GetAccountByProvider(ctx, "email", oldEmail)
	if err == nil {
		acc.ProviderAccountID = newEmail
		if _, err := p.db.UpdateAccount(ctx, acc); err != nil {
			return err
		}
	}

	user.Email = newEmail
	user.EmailVerified = false
	if _, err := p.db.UpdateUser(ctx, user); err != nil {
		return err
	}

	if p.evCfg.SendVerificationEmail != nil {
		_ = p.issueVerificationEmail(r, user)
	}

	return nil
}

func jsonError(w http.ResponseWriter, message string, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}
