package database_test

import (
	"context"
	"database/sql"
	"errors"
	"io/fs"
	"strings"
	"sync"
	"testing"
	"testing/fstest"

	"github.com/pressly/goose/v3"

	"example.com/shop/internal/database"
	"example.com/shop/internal/database/dbtest"
)

func TestOpenAppliesMigrations(t *testing.T) {
	ctx := t.Context()
	db := dbtest.Open(t)

	if _, err := db.ExecContext(ctx, "INSERT INTO items (name) VALUES ('x')"); err != nil {
		t.Fatalf("insert into items: %v", err)
	}
	var n int
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM items").Scan(&n); err != nil {
		t.Fatalf("count items: %v", err)
	}
	if n != 1 {
		t.Errorf("items = %d, want 1", n)
	}
	if got, want := appliedMigrations(t, db), migrationCount(t); got != want {
		t.Errorf("%d applied migrations recorded, want %d", got, want)
	}
}

func TestOpenTwiceKeepsData(t *testing.T) {
	ctx := t.Context()
	url := dbtest.URL(t)
	for i := range 2 {
		db, err := database.Open(ctx, url)
		if err != nil {
			t.Fatalf("Open() #%d error = %v", i+1, err)
		}
		if i == 0 {
			if _, err := db.ExecContext(ctx, "INSERT INTO items (name) VALUES ('x')"); err != nil {
				t.Fatal(err)
			}
		} else {
			var n int
			if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM items").Scan(&n); err != nil || n != 1 {
				t.Errorf("after reopening: items = %d, err = %v, want 1", n, err)
			}
			// Each migration is recorded once: the second Open applied none.
			if got, want := appliedMigrations(t, db), migrationCount(t); got != want {
				t.Errorf("after reopening: %d applied migrations recorded, want %d", got, want)
			}
		}
		if err := db.Close(); err != nil {
			t.Fatal(err)
		}
	}
}

func TestOpenAppliesNewMigration(t *testing.T) {
	ctx := t.Context()
	url := dbtest.URL(t)
	db, err := database.Open(ctx, url)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	if _, err := db.ExecContext(ctx, "INSERT INTO items (name) VALUES ('x')"); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	// A version above any real migration, so the test never replaces one.
	fsys := withMigration(t, "99999_add_note.sql", `-- +goose Up
ALTER TABLE items ADD COLUMN note TEXT NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE items DROP COLUMN note;
`)
	db, err = database.OpenFS(ctx, url, fsys)
	if err != nil {
		t.Fatalf("open() with a new migration: error = %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	var name, note string
	if err := db.QueryRowContext(ctx, "SELECT name, note FROM items").Scan(&name, &note); err != nil {
		t.Fatalf("select the existing item with the new column: %v", err)
	}
	if name != "x" || note != "" {
		t.Errorf("item = (%q, %q), want (\"x\", \"\")", name, note)
	}
	if got, want := appliedMigrations(t, db), migrationCount(t)+1; got != want {
		t.Errorf("%d applied migrations recorded, want %d", got, want)
	}
}

func TestOpenReportsFailingMigration(t *testing.T) {
	ctx := t.Context()
	url := dbtest.URL(t)
	fsys := withMigration(t, "99999_broken.sql", `-- +goose Up
ALTER TABLE no_such_table ADD COLUMN note TEXT;

-- +goose Down
SELECT 1;
`)
	db, err := database.OpenFS(ctx, url, fsys)
	if err == nil {
		_ = db.Close()
		t.Fatal("open() with a failing migration succeeded")
	}
	var partial *goose.PartialError
	if !errors.As(err, &partial) || partial.Failed.Source.Version != 99999 || !strings.Contains(err.Error(), "99999") {
		t.Fatalf("open() error = %v, want an error naming version 99999", err)
	}

	// The migrations before the failing one stay applied.
	db, err = database.Open(ctx, url)
	if err != nil {
		t.Fatalf("Open() after the failure: error = %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if got, want := appliedMigrations(t, db), migrationCount(t); got != want {
		t.Errorf("%d applied migrations recorded, want %d", got, want)
	}
	if _, err := db.ExecContext(ctx, "INSERT INTO items (name) VALUES ('x')"); err != nil {
		t.Errorf("insert into items: %v", err)
	}
}

// TestOpenConcurrently starts two instances on one empty database at once:
// the migration lock lets both start and applies each migration once.
func TestOpenConcurrently(t *testing.T) {
	ctx := t.Context()
	url := dbtest.URL(t)

	dbs := make([]*sql.DB, 2)
	errs := make([]error, 2)
	var wg sync.WaitGroup
	for i := range dbs {
		wg.Go(func() { dbs[i], errs[i] = database.Open(ctx, url) })
	}
	wg.Wait()
	for i, db := range dbs {
		if errs[i] != nil {
			t.Errorf("Open() #%d error = %v", i+1, errs[i])
			continue
		}
		t.Cleanup(func() { _ = db.Close() })
	}
	if t.Failed() {
		return
	}

	var versions, rows int
	err := dbs[0].QueryRowContext(ctx,
		"SELECT COUNT(DISTINCT version_id), COUNT(*) FROM goose_db_version WHERE version_id > 0").Scan(&versions, &rows)
	if err != nil {
		t.Fatalf("count applied migrations: %v", err)
	}
	if want := migrationCount(t); versions != want || rows != want {
		t.Errorf("goose_db_version has %d rows for %d versions, want one row for each of %d", rows, versions, want)
	}
}

// TestOpenHidesPassword needs no server: the URL is rejected before any
// connection is made.
func TestOpenHidesPassword(t *testing.T) {
	_, err := database.Open(context.Background(), "postgres://app:s3cret@localhost:5432/app?sslmode=bogus")
	if err == nil {
		t.Fatal("Open() with an invalid sslmode succeeded")
	}
	if strings.Contains(err.Error(), "s3cret") {
		t.Errorf("Open() error = %q, which contains the password", err)
	}
}

// withMigration returns the embedded migrations plus the migration name
// with the content sql.
func withMigration(t *testing.T, name, sql string) fs.FS {
	t.Helper()
	embedded := embeddedMigrations(t)
	files, err := fs.Glob(embedded, "*.sql")
	if err != nil {
		t.Fatal(err)
	}
	fsys := fstest.MapFS{name: {Data: []byte(sql)}}
	for _, f := range files {
		data, err := fs.ReadFile(embedded, f)
		if err != nil {
			t.Fatal(err)
		}
		fsys[f] = &fstest.MapFile{Data: data}
	}
	return fsys
}

// migrationCount returns the number of embedded migrations.
func migrationCount(t *testing.T) int {
	t.Helper()
	files, err := fs.Glob(embeddedMigrations(t), "*.sql")
	if err != nil {
		t.Fatal(err)
	}
	return len(files)
}

func embeddedMigrations(t *testing.T) fs.FS {
	t.Helper()
	fsys, err := fs.Sub(database.Embedded, "migrations")
	if err != nil {
		t.Fatal(err)
	}
	return fsys
}

// appliedMigrations returns the number of migrations recorded as applied
// in the goose_db_version table of db's schema.
func appliedMigrations(t *testing.T, db *sql.DB) int {
	t.Helper()
	var n int
	// Version 0 is the row goose adds when it creates the table.
	if err := db.QueryRowContext(t.Context(), "SELECT COUNT(*) FROM goose_db_version WHERE version_id > 0 AND is_applied").Scan(&n); err != nil {
		t.Fatalf("count applied migrations: %v", err)
	}
	return n
}
