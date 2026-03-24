// Package sqlite provides a goauth db.Adapter backed by SQLite.
//
// The caller is responsible for opening the *sql.DB with their preferred
// SQLite driver (e.g. "modernc.org/sqlite" or "github.com/mattn/go-sqlite3").
//
// Usage:
//
//	import (
//	    "database/sql"
//	    _ "modernc.org/sqlite"
//
//	    "github.com/Cozzytree/goauth"
//	    "github.com/Cozzytree/goauth/adapters/sqlite"
//	)
//
//	sqlDB, _ := sql.Open("sqlite", "./data.db")
//	adapter := sqlite.New(sqlDB)
//	adapter.AutoMigrate(ctx)   // create tables once at startup
//
//	auth := goauth.New(goauth.Config{DB: adapter, ...})
package sqlite

import (
	"database/sql"

	"github.com/Cozzytree/goauth/adapters/sqlcore"
)

// New returns a *sqlcore.SQLAdapter configured for SQLite.
// It implements db.Adapter and exposes AutoMigrate for schema creation.
func New(db *sql.DB) *sqlcore.SQLAdapter {
	return sqlcore.New(db, sqlcore.SQLite)
}
