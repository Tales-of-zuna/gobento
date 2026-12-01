# Tasks

## 1. Version rule

- [x] 1.1 Add `github.com/pressly/goose/v3` to `components/versions.yaml` per design D6 (default `v3.30.2`, floor = oldest v3 with `NewProvider`, `WithSessionLocker`, `lock.NewPostgresSessionLocker` that builds with the catalog's Go floor); verify `go test ./internal/compat/...` passes and `gobento list` shows the module under both database components

## 2. Database components

- [x] 2.1 SQLite: replace `files/database/schema.sql.tmpl` with `files/database/migrations/00001_init.sql.tmpl` (design D3); change `database.go.tmpl` to embed the directory and run goose `DialectSQLite3` `Provider.Up` in `Open` via unexported `open(ctx, dsn, fsys)` (D2); set `provides: sql-schema: migrations`; verify generating `--db sqlite --data sqlc` and `--db sqlite --data gorm` builds and `go test ./...` passes in both
- [x] 2.2 PostgreSQL: same as 2.1 with `DialectPostgres` and `WithSessionLocker(lock.NewPostgresSessionLocker())`; verify generating `--db postgres --data sqlc` and `--data gorm` builds and `go test ./...` passes with `TEST_DATABASE_URL` set to a local postgres:18
- [x] 2.3 Generated tests in both `database_test.go.tmpl`: "Reopening" (second open applies nothing, data kept) and "New migration on an existing database" (extra `fstest.MapFS` migration adds a column; only it runs; existing rows kept) and "Failing migration" (bad SQL in version 2 → error naming it, version 1 stays applied); PostgreSQL also "Concurrent start" (two goroutines open one fresh schema; both succeed; one version row per migration); verify these pass in generated projects for both databases
- [x] 2.4 `contrib/make.tmpl` of both databases: `migration` target per design D5; verify in a generated project that `make migration name=add_note` creates `00002_add_note.sql` with `-- +goose Up` and `-- +goose Down`, and that `go test ./...` still passes after deleting it

## 3. Data-access components

- [x] 3.1 `data/sqlc` and `data/gorm`: `requires: sql-schema: [migrations]`; sqlc `sqlc.yaml.tmpl` keeps the trait path (now the directory); GORM store comments say migrations instead of `schema.sql`; verify the CI "sqlc output is current" check (`sqlc diff`) passes for sqlite and postgres projects and the shipped `sqlcgen` files are unchanged

## 4. Goldens and gobento tests

- [ ] 4.1 Update `internal/compose/golden_test.go` (expects `<db dir>/migrations/00001_init.sql`) and `internal/cli/list_test.go` (`sql-schema=migrations`); regenerate goldens with `go test ./internal/compose -run TestGolden -update` and the list goldens under `internal/cli/testdata/list/`; verify `go test ./...` passes in gobento and the golden diffs only show the migration changes
- [ ] 4.2 Run the integration test locally for the Linux combinations with defaults and with floors (`TEST_DATABASE_URL` set); verify every combination builds, vets, lints and tests green

## 5. Documentation

- [ ] 5.1 Update component notes (`components/database/{sqlite,postgres}/notes.md.tmpl`, `components/data/{sqlc,gorm}/notes.md.tmpl`) and the architecture README templates: how migrations run on start, `make migration name=...`, and moving an existing `schema.sql` project to goose; verify a generated README's commands run as written
- [ ] 5.2 Update `README.md`, `CONTRIBUTING.md` and the website docs pages that mention `schema.sql` (`cli/list.mdx`, `cli/new.mdx`, `concepts/components.mdx`, `concepts/slots-and-contracts.mdx`, `concepts/traits.mdx`, `contributing/adding-a-component.mdx`, `getting-started/choose-your-stack.mdx`, `getting-started/quick-start.mdx`); verify `grep -rn "schema.sql"` finds no stale mention outside archived changes and the documented `gobento list` output matches the real output
- [ ] 5.3 Run `openspec validate add-goose-migrations --strict`; verify it is valid

## Workflow follow-up

- Open a pull request; after CI is green on all three OSes and review, archive the change.
