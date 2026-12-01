// Package database opens the PostgreSQL database and
// applies its migrations. It uses pgx, a pure-Go driver, through
// database/sql, so the application builds without cgo.
package database

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"

	_ "github.com/jackc/pgx/v5/stdlib" // registers the "pgx" driver
	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/lock"
)

// DefaultURL is the database the application uses when DATABASE_URL is
// unset: the database shop of a local development server, as
// started by the command in README.md. Set DATABASE_URL everywhere else.
const DefaultURL = "postgres://postgres:postgres@localhost:5432/shop?sslmode=disable" //nolint:gosec // G101: the well-known password of a local development server, not a secret

// migrations holds the goose SQL migrations, applied in version order.
//
//go:embed migrations/*.sql
var migrations embed.FS

// Open opens the PostgreSQL database at url, a postgres:// URL or a
// key=value connection string, and applies every migration in migrations/
// that it has not applied yet. Errors do not repeat url, which may contain a
// password.
func Open(ctx context.Context, url string) (*sql.DB, error) {
	fsys, err := fs.Sub(migrations, "migrations")
	if err != nil {
		return nil, fmt.Errorf("read migrations: %w", err)
	}
	return open(ctx, url, fsys)
}

// open is Open with the migrations of fsys, so that tests can add some.
func open(ctx context.Context, url string, fsys fs.FS) (*sql.DB, error) {
	db, err := sql.Open("pgx", url)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	if err := migrate(ctx, db, fsys); err != nil {
		return nil, errors.Join(fmt.Errorf("apply migrations: %w", err), db.Close())
	}
	return db, nil
}

// migrate applies the pending migrations of fsys and records each in the
// goose_db_version table of the connection's schema. It holds a PostgreSQL
// advisory lock while it works, so instances that start together apply each
// migration once. The lock is shared by every schema of the database; a
// waiting instance tries again every second for up to five minutes.
func migrate(ctx context.Context, db *sql.DB, fsys fs.FS) error {
	locker, err := lock.NewPostgresSessionLocker(lock.WithLockTimeout(1, 300))
	if err != nil {
		return err
	}
	p, err := goose.NewProvider(goose.DialectPostgres, db, fsys, goose.WithSessionLocker(locker))
	if err != nil {
		return err
	}
	_, err = p.Up(ctx)
	return err
}
