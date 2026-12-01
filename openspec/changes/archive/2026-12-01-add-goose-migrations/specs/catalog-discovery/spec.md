# Spec Delta

## MODIFIED Requirements

### Requirement: List the components
`gobento list components` SHALL print every component kind in canonical order
with its title, the `gobento new` flag that selects it, and its description,
and under each kind every component in catalog order with its name, title,
description, and the traits it provides and requires. `--kind <kind>` SHALL
restrict the output to one kind; an unknown kind SHALL be an error that names
the known kinds.

#### Scenario: All components
- **WHEN** a user runs `gobento list components`
- **THEN** the output lists each kind with its flag, for example `Database (--db)`, and under it each component of the catalog, for example `postgres` with the title `PostgreSQL` and `provides: conn=database/sql, sql-dialect=postgresql, sql-schema=migrations`

#### Scenario: One kind
- **WHEN** a user runs `gobento list components --kind framework`
- **THEN** the output lists only the HTTP framework kind and its components

#### Scenario: Unknown kind
- **WHEN** a user runs `gobento list components --kind db`
- **THEN** gobento exits with status 1 and reports that `db` is not a kind, naming `architecture, framework, database, data, frontend, css`
