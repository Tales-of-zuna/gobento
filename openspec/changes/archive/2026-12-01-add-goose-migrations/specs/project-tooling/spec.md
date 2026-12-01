# Spec Delta

## MODIFIED Requirements

### Requirement: Continuous integration workflow
The CI workflow SHALL run on pushes to `main` and on pull requests, with
read-only repository permissions, and SHALL check that `go.mod` and `go.sum`
are tidy, build, vet, lint with golangci-lint, run the tests with the race
detector, and build the Docker image. Every action SHALL be pinned by full
commit SHA. The workflow SHALL pass actionlint.

#### Scenario: Valid workflow
- **WHEN** actionlint checks the generated `.github/workflows/ci.yml` of any supported selection
- **THEN** it reports no problems

#### Scenario: Actions pinned by SHA
- **WHEN** a project is generated
- **THEN** every `uses:` in its workflow names a 40-character commit SHA, followed by a comment with the release version

#### Scenario: Database tests run in CI
- **WHEN** a project is generated with `--db postgres`
- **THEN** its workflow starts a PostgreSQL service container and sets `TEST_DATABASE_URL` for the tests, so the database tests run instead of being skipped

#### Scenario: No server for file databases
- **WHEN** a project is generated with `--db sqlite`
- **THEN** its workflow starts no service container and sets no `TEST_DATABASE_URL`

#### Scenario: Generated code is checked in CI
- **WHEN** a project is generated with `--data sqlc`
- **THEN** its workflow fails when the committed sqlc code differs from what the pinned sqlc generates from the queries and the migrations

