# Spec Delta

## MODIFIED Requirements

### Requirement: PostgreSQL database
gobento SHALL offer PostgreSQL as a database (`--db postgres`), using a
pure-Go driver so that the generated project builds without a C compiler on
Linux, macOS, and Windows. The generated README SHALL explain how to start a
local PostgreSQL server, how to point the application and its tests at a
server, how migrations are applied, and how to add one.

#### Scenario: PostgreSQL project
- **WHEN** the user runs `gobento new shop --module example.com/shop --arch mvc --framework nethttp --db postgres --data sqlc`
- **THEN** a project is created whose `go.mod` requires the PostgreSQL driver and goose at their default versions and no SQLite driver
- **AND** its README contains a command that starts a PostgreSQL server matching the default connection string

#### Scenario: Database is a choice
- **WHEN** the user runs `gobento new shop` without `--db` and without a terminal
- **THEN** gobento exits non-zero naming `--db` and listing `postgres` and `sqlite`, and writes nothing
