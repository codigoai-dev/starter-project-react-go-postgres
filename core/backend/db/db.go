// Package db is the one database connection pool: db.Get().QueryContext(ctx, "select ... where id = $1", id)
package db

import (
	"database/sql"
	"os"
	"sync"

	_ "github.com/jackc/pgx/v5/stdlib" // the PostgreSQL driver
)

// URL is the database address, from DATABASE_URL.
func URL() string {
	if url := os.Getenv("DATABASE_URL"); url != "" {
		return url
	}
	return "postgres://postgres:postgres@localhost:5432/app?connect_timeout=5"
}

// Get opens the pool on first use, so a project without data needs no database.
var Get = sync.OnceValue(func() *sql.DB {
	pool, err := sql.Open("pgx", URL())
	if err != nil {
		panic(err)
	}
	pool.SetMaxOpenConns(10)
	return pool
})
