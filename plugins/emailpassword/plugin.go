// Package emailpassword provides the email + password authentication plugin.
//
// Routes mounted under BasePath:
//
//	POST /sign-up/email            – register a new account
//	POST /sign-in/email            – authenticate with email + password
//	POST /sign-out                 – invalidate the current session
//	POST /change-password          – change password          (session required)
//	POST /forgot-password          – request a password-reset email
//	POST /reset-password           – complete a password reset with token
//	POST /send-verification-email  – resend the email-verification link
//	GET  /verify-email             – confirm email-verification token
//	POST /change-email             – request an email address change (session required)
//	GET  /verify-email-change      – confirm the new email address with token
//	PATCH /update-user             – update name / image       (session required)
//	POST /delete-account           – delete account            (session required)
package emailpassword

import (
	"net/http"

	goauth "github.com/Cozzytree/goauth"
	"github.com/Cozzytree/goauth/db"
	"github.com/Cozzytree/goauth/session"
)

type SendPasswordResetEmailFunc func(user *db.User, url string) error

type Config struct {
	MinPasswordLength      int
	MaxPasswordLength      int
	SendPasswordResetEmail SendPasswordResetEmailFunc
	BaseURL                string
}

type Plugin struct {
	cfg      Config
	evCfg    goauth.EmailVerificationConfig
	userCfg  goauth.UserConfig
	db       db.Adapter
	sessions *session.Manager
	basePath string
}

func New(cfg Config) *Plugin {
	if cfg.MinPasswordLength == 0 {
		cfg.MinPasswordLength = defaultMinPasswordLen
	}
	if cfg.MaxPasswordLength == 0 {
		cfg.MaxPasswordLength = defaultMaxPasswordLen
	}
	return &Plugin{cfg: cfg}
}

func (p *Plugin) ID() string { return "emailpassword" }

func (p *Plugin) Init(ctx *goauth.Context) error {
	p.db = ctx.DB
	p.sessions = ctx.Sessions
	p.basePath = ctx.Config.BasePath
	p.evCfg = ctx.Config.EmailVerification
	p.userCfg = ctx.Config.User

	if p.evCfg.ExpiresIn == 0 {
		p.evCfg.ExpiresIn = defaultVerificationTTL
	}

	return nil
}

func (p *Plugin) Routes() map[string]http.HandlerFunc {
	routes := map[string]http.HandlerFunc{
		"POST /sign-up/email":           p.handleSignUp,
		"POST /sign-in/email":           p.handleSignIn,
		"POST /sign-out":                p.handleSignOut,
		"POST /change-password":         p.handleChangePassword,
		"POST /forgot-password":         p.handleForgotPassword,
		"POST /reset-password":          p.handleResetPassword,
		"POST /send-verification-email": p.handleSendVerificationEmail,
		"GET /verify-email":             p.handleVerifyEmail,
		"PATCH /update-user":            p.handleUpdateUser,
	}

	if p.userCfg.ChangeEmail.Enabled {
		routes["POST /change-email"] = p.handleChangeEmail
		routes["GET /verify-email-change"] = p.handleVerifyEmailChange
	}
	if p.userCfg.DeleteUser.Enabled {
		routes["POST /delete-account"] = p.handleDeleteAccount
	}

	return routes
}
