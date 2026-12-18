# Proposal

## Why

Trying gobento takes a `go install` and a `PATH` that includes Go's bin
directory, or a manual download and checksum check. Many people who want a Go
project with a React, Vue, or Svelte frontend already have Node.js, and expect
to run a generator with one command, as they do with `npm create vite`.
`npx gobento new shop` would be that command, on every platform gobento
already releases binaries for.

## What Changes

- Publish gobento to npm as seven packages with the same version as the git
  tag: `gobento`, which holds a small JavaScript launcher, and six platform
  packages under `@zunadev`, which hold the GoReleaser binaries
  (`@zunadev/gobento-{linux,darwin,win32}-{x64,arm64}`).
- `gobento` lists the platform packages as `optionalDependencies`, so npm
  downloads only the one for the user's machine. No package has an install
  script.
- The launcher passes arguments, the terminal, signals, and the exit status
  through unchanged, and explains what to do when the platform is unsupported
  or its package is missing (for example with `--omit=optional`).
- A packaging program takes a tag, downloads that GitHub release's archives,
  checks them against `checksums.txt`, and builds the seven tarballs.
- CI runs `npx gobento` from packed tarballs on Linux, macOS, and Windows,
  including exit codes, the interactive questions, and Ctrl-C.
- A new workflow publishes from GitHub Actions with npm trusted publishing
  (OIDC) and provenance. No npm token is stored anywhere. Each publish waits
  for the maintainer's approval, and publishing is off until the maintainer
  turns it on with a repository variable.
- The maintainer makes the first publish of each package by hand, because npm
  only accepts a trusted publisher for a package that exists. It uses the
  already released v0.2.0.

## Capabilities

### New Capabilities

- `npm-distribution`: installing and running gobento through npm, the contents
  of the npm packages, and how they are published.

### Modified Capabilities

- `website-docs`: the installation guide gains `npx` as an install method.

## Out of Scope

- A `create-gobento` package (`npm create gobento`).
- Other package managers for binaries (Homebrew, Scoop, winget).
- Removing the need for Go: generating a project still runs the Go toolchain.
- Platforms GoReleaser does not build today.

## Impact

- New: `npm/` (launcher, package README, tests),
  `internal/tools/npmrelease/` (packaging and publishing program, and tests),
  `.github/workflows/npm-test.yml`, and `.github/workflows/npm-publish.yml`.
- Changed: `.github/workflows/release.yml` (starts the npm workflow after
  GoReleaser), `.github/workflows/ci.yml` (packaging and `npx` jobs),
  `.github/dependabot.yml` (the test dependency in `npm/`), and `Makefile`
  (`npm-test`).
- Fixed in `internal/generate`: Ctrl-C could be reported as a failed `go`
  command with status 1 when `go` ended first. The specification already asks for
  status 130. Nothing else changes in the `gobento` binary, the component
  catalog, or generated projects.
- GitHub and npm settings the maintainer makes by hand: an `npm` environment
  and the variable `NPM_PUBLISH_ENABLED` in the repository, the first publish, and a trusted publisher per package.
- Documentation updated in this change: `README.md` (usage),
  `website/content/docs/getting-started/installation.mdx`,
  `website/content/docs/getting-started/quick-start.mdx`,
  `website/content/docs/index.mdx`, `website/content/docs/cli/new.mdx`
  (environment), `docs/maintainers.md` (first publish, releases, recovery,
  settings), `CONTRIBUTING.md` (running the npm tests), and the new
  `npm/gobento/README.md` shown on npmjs.com. The `npx` install instructions
  for users are merged only after the first publish.
