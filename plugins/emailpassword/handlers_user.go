package emailpassword

import (
	"encoding/json"
	"net/http"

	"github.com/Cozzytree/goauth/internal/crypto"
)

func (p *Plugin) handleUpdateUser(w http.ResponseWriter, r *http.Request) {
	sess, err := p.sessions.Get(r.Context(), r)
	if err != nil {
		jsonError(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var req updateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, "invalid request body", http.StatusBadRequest)
		return
	}

	user, err := p.db.GetUserByID(r.Context(), sess.UserID)
	if err != nil {
		jsonError(w, "user not found", http.StatusNotFound)
		return
	}

	if req.Name != nil {
		user.Name = *req.Name
	}
	if req.Image != nil {
		user.Image = *req.Image
	}

	if hook := p.userCfg.UpdateUser.BeforeUpdate; hook != nil {
		if err := hook(user); err != nil {
			jsonError(w, err.Error(), http.StatusBadRequest)
			return
		}
	}

	updated, err := p.db.UpdateUser(r.Context(), user)
	if err != nil {
		jsonError(w, "could not update user", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"user": updated})
}

func (p *Plugin) handleDeleteAccount(w http.ResponseWriter, r *http.Request) {
	sess, err := p.sessions.Get(r.Context(), r)
	if err != nil {
		jsonError(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var req deleteAccountRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, "invalid request body", http.StatusBadRequest)
		return
	}

	user, err := p.db.GetUserByID(r.Context(), sess.UserID)
	if err != nil {
		jsonError(w, "user not found", http.StatusNotFound)
		return
	}

	acc, accErr := p.db.GetAccountByProvider(r.Context(), "email", user.Email)
	if accErr == nil && acc.PasswordHash != nil {
		if req.Password == "" || !crypto.VerifyPassword(*acc.PasswordHash, req.Password) {
			jsonError(w, "password is required to delete account", http.StatusUnauthorized)
			return
		}
	}

	if hook := p.userCfg.DeleteUser.BeforeDelete; hook != nil {
		if err := hook(user); err != nil {
			jsonError(w, err.Error(), http.StatusForbidden)
			return
		}
	}

	if err := p.db.DeleteUser(r.Context(), user.ID); err != nil {
		jsonError(w, "could not delete account", http.StatusInternalServerError)
		return
	}

	_ = p.sessions.DeleteAllForUser(r.Context(), user.ID)
	p.sessions.Delete(r.Context(), w, r)

	if hook := p.userCfg.DeleteUser.AfterDelete; hook != nil {
		if err := hook(user); err != nil {
			jsonError(w, "after delete hook failed", http.StatusInternalServerError)
			return
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "account deleted"})
}
