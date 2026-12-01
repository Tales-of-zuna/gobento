# Proposal

## Why

Generated projects apply one `schema.sql` with `CREATE TABLE IF NOT EXISTS` every time the database is opened. That works for the first version of a schema and breaks on the second: adding a column, renaming one or moving data cannot be expressed, and a running database silently keeps its old tables. Every project that goes to production has to replace this by hand. Versioned migrations are the missing piece between "generated" and "deployable".

## What Changes

- **BREAKING (generated output):** each database component ships a `migrations/` directory with `00001_init.sql` (goose `Up` and `Down` sections) instead of `schema.sql`. The directory sits in the database slot, as `schema.sql` does today.
- The database slot's `Open` applies pending migrations with goose (`github.com/pressly/goose/v3`) from the embedded directory, recording applied versions in the database. On PostgreSQL it holds a session lock while migrating so several instances can start at once.
- The `sql-schema` trait value changes from `schema.sql` to `migrations`; sqlc reads the directory (it understands goose annotations) and the GORM store keeps never creating or altering tables.
- Generated `Makefile` gains `make migration name=<name>`, which creates the next sequentially numbered SQL migration with the project's pinned goose.
- Isolated test databases are unchanged for users: each test's database gets all migrations applied through `Open`.
- goose joins `components/versions.yaml` as a library of both database components, with a range and default like every other module.
- Docs, generated READMEs and component notes describe migrations instead of `schema.sql`.

**Out of scope:** down-migration commands in the generated app, a migrate-only CLI subcommand in the generated app, migration tools other than goose, GORM `AutoMigrate`.

## Capabilities

### New Capabilities

(none)

### Modified Capabilities

- `component-composition`: the database schema becomes versioned migrations applied on open; test databases get migrations applied.
- `project-generation`: the PostgreSQL README requirement says how migrations are applied and added.
- `catalog-discovery`: the listed `sql-schema` trait value becomes `migrations`.
- `project-tooling`: CI's sqlc check reads the migrations.

## Impact

- `components/database/{sqlite,postgres}`: `files/database/schema.sql.tmpl` → `files/database/migrations/00001_init.sql.tmpl`, `database.go.tmpl`, `database_test.go.tmpl`, `component.yaml` (trait), `contrib/make.tmpl`, `notes.md.tmpl`.
- `components/data/{sqlc,gorm}`: `requires` trait value, `sqlc.yaml.tmpl` path, store comments, `notes.md.tmpl`.
- `components/versions.yaml`: new `github.com/pressly/goose/v3` entry.
- Goldens: `internal/compose/testdata/golden*`, `golden-components/`, `internal/cli/testdata/list/*`; tests `internal/compose/golden_test.go`, `internal/cli/list_test.go`.
- Docs: `README.md`, `CONTRIBUTING.md`, architecture README templates, `website/content/docs/` pages that mention `schema.sql`.
- Existing generated projects are not touched; the change applies to newly generated ones.
