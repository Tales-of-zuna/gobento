## ADDED Requirements

### Requirement: Run gobento with npx
`npx gobento` SHALL run the gobento release binary for the user's platform on
Linux, macOS, and Windows, on x64 and arm64, without a separate install step.
The npm version SHALL equal the git tag without its leading `v`.

#### Scenario: Version
- **WHEN** a user runs `npx gobento@X.Y.Z --version` on a supported platform
- **THEN** it prints `gobento version X.Y.Z` and exits with status 0

#### Scenario: Generate a project
- **WHEN** Go is installed and a user runs `npx gobento new shop` with a supported selection
- **THEN** the project is created exactly as by the release binary

#### Scenario: Linux with musl
- **WHEN** gobento from npm runs on a Linux distribution that uses musl, such as Alpine
- **THEN** it works as on a distribution that uses glibc

### Requirement: No install scripts
No gobento npm package SHALL declare an install script, and installing one
SHALL NOT download anything outside the npm registry. npm SHALL install only
the platform package that matches the user's machine.

#### Scenario: Scripts are disabled
- **WHEN** a user installs `gobento` with `--ignore-scripts`
- **THEN** `gobento` works

### Requirement: The launcher is transparent
The launcher SHALL pass the arguments, standard input, output, and error, and
the terminal to the binary unchanged, and SHALL exit with the binary's exit
status. It SHALL NOT exit before the binary does.

#### Scenario: Failure status
- **WHEN** the binary exits with status 1
- **THEN** the launcher exits with status 1 and prints nothing of its own

#### Scenario: Interactive questions
- **WHEN** a user runs `npx gobento new` in a terminal
- **THEN** gobento asks its questions as the release binary does

#### Scenario: Ctrl-C at a question
- **WHEN** the user presses Ctrl-C at a question
- **THEN** gobento prints `interrupted; nothing was left behind` and the status is 130

#### Scenario: Ctrl-C during generation
- **WHEN** the user presses Ctrl-C while a project is being generated
- **THEN** the launcher waits until gobento has removed what it created, and exits with status 130

#### Scenario: Termination signal
- **WHEN** the launcher receives SIGTERM on Linux or macOS
- **THEN** it forwards the signal to the binary and exits with the binary's status

### Requirement: Explain a missing binary
When the launcher cannot run a binary for the platform, it SHALL exit with
status 1 and print a message that says why and what to do, without a stack
trace.

#### Scenario: Optional dependencies were omitted
- **WHEN** `gobento` was installed with `--omit=optional` and the user runs it
- **THEN** the message names the missing platform package and says to install with `--include=optional`

#### Scenario: Unsupported platform
- **WHEN** the launcher runs on a platform without a platform package
- **THEN** the message names the platform, lists the supported ones, and points to `go install`

### Requirement: Go is still required to generate
Running gobento through npm SHALL report a missing `go` command as the release
binary does. Commands that do not need Go SHALL work without it.

#### Scenario: Go is not on PATH
- **WHEN** a user runs `npx gobento new shop` with a supported selection and no `go` command on `PATH`
- **THEN** the message says that Go was not found and links to https://go.dev/dl/, nothing is written, and the status is 1

#### Scenario: Listing without Go
- **WHEN** a user runs `npx gobento list` without Go installed
- **THEN** it prints the catalog and exits with status 0

### Requirement: npm serves the released binaries
The binary in each platform package SHALL be identical to the one in the GitHub
release archive of the same version, whose checksum SHALL be verified before
packaging. On Linux and macOS it SHALL be executable.

#### Scenario: Pack an existing release
- **WHEN** the maintainer packs the tag of any published release
- **THEN** seven tarballs with that release's version and binaries are written

#### Scenario: Checksum mismatch
- **WHEN** an archive does not match its entry in `checksums.txt`
- **THEN** packaging fails and nothing is published

#### Scenario: Executable bit
- **WHEN** a Linux or macOS platform package is packed
- **THEN** the binary inside the tarball has mode 0755

### Requirement: Publishing without stored credentials
Releases SHALL be published to npm from GitHub Actions with trusted publishing
and provenance, after the maintainer's approval. The repository and its
settings SHALL NOT hold an npm token. The first publish of each package SHALL
be made by the maintainer with their own npm login, following documented steps,
and no script or workflow SHALL ask for a password, one-time code, or token.

#### Scenario: Release is published
- **WHEN** a release has its GoReleaser archives and the maintainer approves the npm publish
- **THEN** all seven packages are published at the release's version with provenance that names the released commit

#### Scenario: Approval is withheld
- **WHEN** the maintainer does not approve the npm publish
- **THEN** nothing is published to npm, and the GitHub release is unaffected

#### Scenario: Publishing is not turned on
- **WHEN** a release is made and the repository variable `NPM_PUBLISH_ENABLED` is not `true`
- **THEN** no workflow publishes to npm, and the release succeeds

### Requirement: Safe publish order and retries
The platform packages SHALL be published and available before `gobento`.
Publishing SHALL be safe to run again for the same tag.

#### Scenario: Publish stops halfway
- **WHEN** some packages were published before a failure and the workflow runs again on the same tag
- **THEN** it skips the published packages and publishes the rest, with `gobento` last

#### Scenario: Published files differ
- **WHEN** a package already exists at that version with different files
- **THEN** the workflow stops with an error and publishes nothing more

### Requirement: npm packages are tested before release
CI SHALL run gobento with `npx` from the packed tarballs on Linux, macOS, and
Windows, covering exit statuses, the interactive questions, Ctrl-C, and a
missing `go` command.

#### Scenario: Pull request changes the launcher
- **WHEN** a pull request breaks exit statuses, questions, or Ctrl-C on one of the three systems
- **THEN** CI fails on that system
