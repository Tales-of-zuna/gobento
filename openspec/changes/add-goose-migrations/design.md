# Design

## Context

See proposal.md for why. Today each database component (`components/database/{sqlite,postgres}`) ships `files/database/schema.sql.tmpl`, embedded by `database.go.tmpl` and executed as one multi-statement query in `Open` on every start. Both data components require trait `sql-schema: schema.sql`; sqlc's `sqlc.yaml.tmpl` reads `{{.Slots.database.Dir}}/{{index .Traits "sql-schema"}}`. Test support (`dbtest`) opens each test's database through the slot's `Open`, so whatever `Open` does, tests get. goose v3.30.2 is the current release.

## Goals / Non-Goals

**Goals:**
- Versioned, ordered, applied-once migrations in every generated project, with no change to architectures, frameworks or the entry point.
- Same behavior on SQLite and PostgreSQL, on Linux, macOS and Windows.
- No new tool the user must install.

**Non-Goals:**
- Running down migrations from the app, a `migrate` subcommand, or choosing the migration tool (goose only, no new kind).

## Decisions

### D1. Fold goose into the database components (no new component kind)
Kinds are hard-coded in Go (catalog constants, `Selection`, CLI flags, list, catalogjson, embed list, website configurator) and the spec counts "six kinds". A single-option kind would add all that code for a choice nobody makes. Folding goose into both database components is catalog data only: templates, a `versions.yaml` module entry, a trait value. If a second migration tool is ever wanted, a kind can be introduced then.

### D2. goose Provider API, embedded directory
`database.go.tmpl` embeds `//go:embed migrations/*.sql`, takes `fs.Sub(..., "migrations")`, and in `Open`, after the connection is set up as today, runs:

```go
p, err := goose.NewProvider(goose.DialectPostgres /* or DialectSQLite3 */, db, fsys, opts...)
_, err = p.Up(ctx)
```

The Provider API (not the global `goose.Up`) is used because it holds no package-level state, takes a context, and accepts a session locker. It is quiet by default, so `Open` prints nothing. Errors are wrapped as `apply migrations: %w`, and goose's error names the failing version. On failure `Open` closes the connection, as today.

- PostgreSQL: `goose.WithSessionLocker(locker)` with `lock.NewPostgresSessionLocker()` (advisory lock), so concurrent starts migrate once.
- SQLite: no locker; the file database already runs with `SetMaxOpenConns(1)` and one process.

Each component picks its dialect constant in its own template, so no trait is needed for it.

### D3. Migration files
`files/database/migrations/00001_init.sql.tmpl` holds today's `CREATE TABLE items` (without `IF NOT EXISTS`: goose guarantees it runs once) under `-- +goose Up`, and `DROP TABLE items;` under `-- +goose Down`. Sequential numbering (`00001_`), not timestamps: generated projects are small teams, and sequential files sort and review cleanly. The goose version table (`goose_db_version`) is created by goose in the connection's schema, so the per-test PostgreSQL schema keeps it isolated and drops it with the schema.

### D4. Trait value `migrations`
Both database components provide `sql-schema: migrations`; `data/sqlc` and `data/gorm` require `sql-schema: [migrations]`. `sqlc.yaml.tmpl` stays `schema: {{.Slots.database.Dir}}/{{index .Traits "sql-schema"}}`, now a directory. sqlc reads goose files and applies only the `Up` sections. The shipped `sqlcgen` code does not change (same table), which the CI "sqlc output is current" job proves.

### D5. `make migration name=<name>`
Added through each database component's `contrib/make.tmpl`:

```make
migration: ## Create a new SQL migration: make migration name=add_note
	go run github.com/pressly/goose/v3/cmd/goose@{{index .Versions "github.com/pressly/goose/v3"}} -dir {{.Slots.database.Dir}}/migrations -s create $(name) sql
```

`go run <pkg>@<version>` builds goose's CLI outside the project's module, so its many driver dependencies never enter the project's `go.sum`. The version is the one pinned in the project, so CLI and library agree. Works the same on all three OSes with `make`.

### D6. Version rule
`components/versions.yaml` gets:

```yaml
github.com/pressly/goose/v3:
  components: [database/sqlite, database/postgres]
  role: library
  range: "<floor> <v4.0.0"
  default: v3.30.2
```

The floor is the oldest v3 that has `NewProvider`, `WithSessionLocker` and `lock.NewPostgresSessionLocker`, and builds with the catalog's Go floor; it is confirmed by the CI floor run (D7).

### D7. Tests
- Per-component goldens and full-project goldens are regenerated (`-update`); `golden_test.go:417` asserts `<db dir>/migrations/00001_init.sql` instead of `schema.sql`.
- New generated test in `database_test.go.tmpl` for both databases: open twice (second open applies nothing, data kept), and a test-only extra migration from an `fstest.MapFS` that adds a column (only it is applied). To make that possible without exporting goose, `Open` delegates to an unexported `open(ctx, url, fsys fs.FS)` that the test calls.
- PostgreSQL concurrency: a generated test opens the same fresh test schema from two goroutines and asserts both succeed and `goose_db_version` has one row per version.
- `TestIntegration` already builds and tests every combination on all OSes with default and floor versions; no change to it.

## Risks / Trade-offs

- [Existing users' projects keep `schema.sql`] → only new projects change; the README notes how to move: put the current schema in `00001_init.sql`, and on an existing database insert version 1 into `goose_db_version` (documented in the database notes).
- [goose pulls new indirect dependencies into generated `go.mod`] → the library package imports only `database/sql` code; drivers stay the project's own. Measured in the golden `go.mod`.
- [`go run ...@version` needs network the first time] → same as `go install`; documented next to the target.
- [Migrations on every `Open` slow startup slightly] → one query to read the version table when nothing is pending.

## Open Questions

(none)

## Implementation notes (decided while building)

- **goose floor `v3.16.0`** (D6): v3.15.1 lacks `ProviderOption` and `WithSessionLocker`; v3.16.0 passed the PostgreSQL checks (per-test schemas, reopen, new migration, concurrent start) and builds with Go 1.26.0.
- **SQLite driver default `v1.61.1` → `v1.62.0`**: goose `>=v3.30.0` requires `modernc.org/sqlite >=v1.62.0`, recorded as a constraint in `versions.yaml`. Pinning sqlite at its floor now also needs `--pin github.com/pressly/goose/v3=v3.16.0`.
- **Lock retry** (D2): `lock.NewPostgresSessionLocker(lock.WithLockTimeout(1, 300))`, retry every second for up to five minutes. The default 5-second interval stalled test packages sharing one server.
- **Test access to `open`** (D7): PostgreSQL tests import `dbtest`, so they are an external test package; `export_test.go` exposes `open` as `OpenFS`.
- **Test-only migrations use version `99999`** (D7), so they never collide with a user's own `00002_...`.
- **Moving an old `schema.sql` project** (Risks): docs say to keep `CREATE TABLE IF NOT EXISTS` in `00001_init.sql`, so it is safe on a database that already has the tables. Simpler than inserting version 1 into `goose_db_version` by hand.
- **`make migration`** fails with a message when `name` is unset.
