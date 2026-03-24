// Package mysql provides a goauth db.Adapter backed by MySQL / MariaDB.
//
// The caller is responsible for opening the *sql.DB with their preferred
// MySQL driver (e.g. "github.com/go-sql-driver/mysql").
//
// Usage:
//
//	import (
//	    "database/sql"
//	    _ "github.com/go-sql-driver/mysql"
//
//	    "github.com/Cozzytree/goauth"
//	    "github.com/Cozzytree/goauth/adapters/mysql"
//	)
//
//	sqlDB, _ := sql.Open("mysql", dsn)
//	adapter := mysql.New(sqlDB)
//	adapter.AutoMigrate(ctx)   // create tables once at startup
//
//	auth := goauth.New(goauth.Config{DB: adapter, ...})
package mysql

import (
	"database/sql"

	"github.com/Cozzytree/goauth/adapters/sqlcore"
)

// New returns a *sqlcore.SQLAdapter configured for MySQL / MariaDB.
// It implements db.Adapter and exposes AutoMigrate for schema creation.
func New(db *sql.DB) *sqlcore.SQLAdapter {
	return sqlcore.New(db, sqlcore.MySQL)
}
