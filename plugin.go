package goauth

import (
	"net/http"

	"github.com/Cozzytree/goauth/db"
	"github.com/Cozzytree/goauth/session"
)

// Plugin is the interface implemented by every goauth plugin.
//
// Plugins extend the auth library with additional authentication methods,
// HTTP routes, and any extra database schema they require.
//
// The lifecycle is:
//  1. New() calls Init() on every plugin, passing the shared Context.
//  2. The plugin stores whatever it needs from Context for later use.
//  3. Handler() calls Routes() to collect every plugin's routes and mounts
//     them under BasePath.
//
// A plugin that encounters a fatal configuration error during Init should
// panic with a descriptive message (same convention as goauth.New itself).
type Plugin interface {
	// ID returns the unique string identifier for this plugin.
	// It is used for logging and de-duplication.
	ID() string

	// Init is called once by New() before any requests are served.
	// Plugins should validate their configuration and store the context.
	Init(ctx *Context) error

	// Routes returns a map of path → HandlerFunc.
	// Paths are relative to BasePath (e.g. "/sign-in/email").
	// The map is read once during Handler() construction.
	Routes() map[string]http.HandlerFunc
}

// Context is the shared object passed to every plugin during Init.
// It gives plugins access to the database, session manager, and the
// top-level configuration without creating circular imports.
type Context struct {
	DB       db.Adapter
	Sessions *session.Manager
	Config   Config
}
