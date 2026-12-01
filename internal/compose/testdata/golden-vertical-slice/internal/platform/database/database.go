// Package database opens the SQLite database and applies
// its migrations. It uses modernc.org/sqlite, a pure-Go driver, so the
// application builds without cgo.
package database

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"

	"github.com/pressly/goose/v3"
	_ "modernc.org/sqlite" // registers the "sqlite" driver
)

// DefaultURL is the database the application uses when DATABASE_URL is
// unset: the file shop.db in the working directory.
const DefaultURL = "shop.db"

// migrations holds the goose SQL migrations, applied in version order.
//
//go:embed migrations/*.sql
var migrations embed.FS

// Open opens the SQLite database at dsn, a file path or a modernc.org/sqlite
// connection string, and applies every migration in migrations/ that it has
// not applied yet.
func Open(ctx context.Context, dsn string) (*sql.DB, error) {
	fsys, err := fs.Sub(migrations, "migrations")
	if err != nil {
		return nil, fmt.Errorf("read migrations: %w", err)
	}
	return open(ctx, dsn, fsys)
}

// open is Open with the migrations of fsys, so that tests can add some.
func open(ctx context.Context, dsn string, fsys fs.FS) (*sql.DB, error) {
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", dsn, err)
	}
	// SQLite allows one writer at a time; a single connection avoids
	// "database is locked" errors and keeps in-memory databases shared.
	db.SetMaxOpenConns(1)

	if err := migrate(ctx, db, fsys); err != nil {
		return nil, errors.Join(fmt.Errorf("apply migrations: %w", err), db.Close())
	}
	return db, nil
}

// migrate applies the pending migrations of fsys and records each in the
// goose_db_version table. A SQLite file has one writer at a time, so it
// needs no lock.
func migrate(ctx context.Context, db *sql.DB, fsys fs.FS) error {
	p, err := goose.NewProvider(goose.DialectSQLite3, db, fsys)
	if err != nil {
		return err
	}
	_, err = p.Up(ctx)
	return err
}
