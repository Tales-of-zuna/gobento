# Spec Delta

## ADDED Requirements

### Requirement: Databases apply versioned migrations on open
Every database component SHALL provide its schema as a directory `migrations` of numbered goose SQL migrations in the database slot, embedded in the binary. Opening the database SHALL apply every pending migration in order, record applied versions in the database, and apply nothing twice. On a server database, migrating SHALL hold a lock so instances starting together migrate once.

#### Scenario: Empty database
- **WHEN** a generated application opens an empty database
- **THEN** every migration is applied in version order and the `items` table exists

#### Scenario: Reopening
- **WHEN** the application opens a database on which every migration is already applied
- **THEN** no migration runs again and the data is unchanged

#### Scenario: New migration on an existing database
- **WHEN** a user adds `00002_add_note.sql` that adds a column to `items`, rebuilds, and opens a database that has items from version 1
- **THEN** only migration 2 is applied, the column exists, and the existing items remain

#### Scenario: Failing migration
- **WHEN** a pending migration fails
- **THEN** opening the database returns an error naming the migration, and the migrations before it stay applied

#### Scenario: Concurrent start on PostgreSQL
- **WHEN** two instances of a PostgreSQL project open the same empty database at the same time
- **THEN** both start successfully and each migration is applied once

### Requirement: Adding a migration
A generated project SHALL offer `make migration name=<name>`, which creates the next sequentially numbered SQL migration with `Up` and `Down` sections in the migrations directory, using the goose version the project pins.

#### Scenario: New migration file
- **WHEN** a user runs `make migration name=add_note` in a freshly generated project
- **THEN** the file `00002_add_note.sql` is created in the migrations directory with `-- +goose Up` and `-- +goose Down` sections

## MODIFIED Requirements

### Requirement: Databases provide isolated test databases
Every database component SHALL provide test support that gives a test of any
slot an empty database of its own with all migrations applied, removed when the
test ends. When the database needs a server, the test support SHALL use the
server named by `TEST_DATABASE_URL` and SHALL skip the test when it is unset.

#### Scenario: File database
- **WHEN** a generated SQLite project runs `go test ./...`
- **THEN** every database and data-access test runs, each against its own temporary database file

#### Scenario: Server database without a test server
- **WHEN** a generated PostgreSQL project runs `go test ./...` with `TEST_DATABASE_URL` unset
- **THEN** the tests that need the server are skipped with a message naming `TEST_DATABASE_URL`, and `go test ./...` succeeds

#### Scenario: Server database with a test server
- **WHEN** a generated PostgreSQL project runs `go test ./...` with `TEST_DATABASE_URL` set to a reachable server
- **THEN** each test that needs the server runs in a separate namespace on it, so packages tested in parallel do not see each other's data, and nothing a test created remains on the server afterwards

### Requirement: The database schema is the single source of truth
A data-access component SHALL read and write the tables defined by the
migrations that the selected database component provides (trait `sql-schema`),
and SHALL NOT create, alter, or migrate tables itself. It SHALL use the
connection the database slot opens instead of opening its own.

#### Scenario: GORM uses the database schema
- **WHEN** a project is generated with `--db sqlite --data gorm` and the application starts on an empty database
- **THEN** the `items` table is created only by the database component's migrations
- **AND** an item created through the store gets its `id` and `created_at` from the database, as defined in those migrations

#### Scenario: GORM wraps the opened connection
- **WHEN** the entry point passes the connection returned by the database slot to the store
- **THEN** the store issues its queries over that connection and opens no other database connection

#### Scenario: sqlc reads the migrations
- **WHEN** a project is generated with `--data sqlc`
- **THEN** its `sqlc.yaml` names the migrations directory as the schema, and the shipped generated code is exactly what the pinned sqlc generates from it
