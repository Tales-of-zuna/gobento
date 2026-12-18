<div align="center">

# gobento

**Generate Go projects from the stack you choose — compatible versions, proven builds.**

[![CI](https://github.com/Tales-of-zuna/gobento/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/Tales-of-zuna/gobento/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/Tales-of-zuna/gobento.svg)](https://pkg.go.dev/github.com/Tales-of-zuna/gobento)
[![Go Report Card](https://goreportcard.com/badge/github.com/Tales-of-zuna/gobento)](https://goreportcard.com/report/github.com/Tales-of-zuna/gobento)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Release](https://img.shields.io/github/v/release/Tales-of-zuna/gobento?sort=semver)](https://github.com/Tales-of-zuna/gobento/releases)
[![Status: early stage](https://img.shields.io/badge/status-early%20stage-orange.svg)](#roadmap)

[Why gobento](#why-gobento) · [Usage](#usage) · [How it works](#how-it-works) · [Contributing](#contributing) · [Roadmap](#roadmap)

</div>

> [!NOTE]
> **gobento v0.1.0 is released.** It is an early, pre-1.0 release: the first
> stack works, but the interface may still change between minor releases. To
> follow what is being built, see the proposals in
> [`openspec/changes/`](openspec/changes).

## Why gobento?

- **Your stack, your choice.** Pick the architecture, HTTP framework, database,
  and data access library for a new project, and optionally a frontend and a
  CSS framework.
- **Versions you can trust.** Choose the Go and module versions you want. They
  are checked against compatibility rules kept as data, and gobento rejects
  combinations that do not work instead of silently changing them.
- **Composed, not copy-pasted.** An architecture defines slots with Go
  contracts between them, and components fill the slots. There is no template
  per combination, so adding a component does not multiply the work.
- **Proven builds.** Every supported backend combination is generated, built,
  and tested in CI on Linux, macOS, and Windows, and the combinations with a
  frontend or a CSS framework are covered pairwise: every two components that
  can be used together with one are built together.
- **Built to stay current.** All versions live in one rules file, so keeping
  up with upstream releases is a one-line, reviewed change instead of a hunt
  through templates.

## Usage

You need [Go](https://go.dev/dl/) 1.26 or newer: gobento uses your Go
toolchain to fetch the exact dependency versions of the project it generates.
Only the React, Vue, and Svelte frontends also need
[Node.js](https://nodejs.org/) v22.12.0 or newer with npm, because gobento
creates them with Vite's official scaffolder.
Install gobento with `go install`:

```sh
go install github.com/Tales-of-zuna/gobento/cmd/gobento@latest
gobento --version
```

If `gobento` is not found, add Go's bin directory to your `PATH`:
`export PATH="$PATH:$(go env GOPATH)/bin"` (the
[installation guide](https://tales-of-zuna.github.io/gobento/docs/getting-started/installation/)
covers Windows).

v0.1.0 installed with `go install` reports its version as `dev`; release
binaries, and later releases installed with `go install`, report the version
number.

Or download a prebuilt binary for Linux, macOS, or Windows from
[GitHub Releases](https://github.com/Tales-of-zuna/gobento/releases), and verify
it against the release's `checksums.txt`:

```sh
gh release download v0.1.0 --repo Tales-of-zuna/gobento \
  --pattern 'gobento_0.1.0_linux_amd64.tar.gz' --pattern checksums.txt
sha256sum --check --ignore-missing checksums.txt   # macOS: shasum -a 256 --check --ignore-missing checksums.txt
tar -xzf gobento_0.1.0_linux_amd64.tar.gz gobento
```

The [installation guide](https://tales-of-zuna.github.io/gobento/docs/getting-started/installation/)
covers every platform, including Windows. To build from a clone instead, run
`make build` or `go install ./cmd/gobento`.

Generate a project. Choose the architecture with `--arch` (`mvc` organizes the
code by layer, `vertical-slice` by feature, `ddd` in domain-driven layers with
an application service), the HTTP framework with
`--framework` (`nethttp`, `chi`, or `gin`), the database with `--db`
(`sqlite` or `postgres`), and the data access with `--data` (`sqlc` or
`gorm`). A frontend is optional: without `--frontend` the project is an
HTTP API; `--frontend htmx` adds server-rendered pages (htmx + templ) at
`/`, and `--frontend react`, `vue`, or `svelte` a TypeScript single-page app
built with Vite and embedded in the binary, with the API under `/api`.
`--css tailwind` styles the frontend with Tailwind CSS: with htmx through the
standalone Tailwind CLI, so no Node.js is needed, and with React, Vue, or
Svelte through Tailwind's Vite plugin; without `--css`, the frontend keeps its
plain CSS. A component kind with a single option is
chosen automatically, and versions come from gobento's compatibility rules. In
a terminal, gobento asks for anything it still needs: run `gobento new` to be
asked for the name, module path, and each component kind with several
options, including the frontend ("None (API only)" first) and, with a
frontend, the CSS framework ("None (plain CSS)" first). Flags skip their
questions; in scripts and CI, name every kind with several options, and add
`--frontend` and `--css` only to get one.

```sh
gobento new shop --module example.com/shop --arch mvc --framework nethttp --db sqlite --data sqlc
cd shop
go test ./...
go run ./cmd/shop
```

More examples:

```sh
# Organize the code by feature instead of by layer
gobento new shop --arch vertical-slice --framework nethttp --db sqlite --data sqlc

# Use domain-driven design: a domain, an application service, and adapters
gobento new shop --arch ddd --framework gin --db postgres --data gorm

# Use GORM instead of sqlc for data access
gobento new shop --arch mvc --framework nethttp --db sqlite --data gorm

# Use PostgreSQL; the project's README shows how to start a local server
gobento new shop --arch mvc --framework chi --db postgres --data sqlc

# Add web pages with htmx and templ; open http://localhost:8080/ after go run
gobento new shop --arch mvc --framework nethttp --db sqlite --data sqlc --frontend htmx

# Style those pages with Tailwind CSS (no Node.js needed)
gobento new shop --arch mvc --framework nethttp --db sqlite --data sqlc --frontend htmx --css tailwind

# Add a React single-page app built with Vite (or vue, svelte); needs Node.js
gobento new shop --arch mvc --framework chi --db sqlite --data sqlc --frontend react

# Style the React app with Tailwind CSS through its Vite plugin
gobento new shop --arch mvc --framework chi --db sqlite --data sqlc --frontend react --css tailwind

# See the files gobento would create, without writing anything
gobento new shop --arch mvc --framework chi --db sqlite --data sqlc --dry-run

# Choose the Go version and a library version within the supported ranges
gobento new shop --arch mvc --framework gin --db sqlite --data sqlc --go 1.26 --pin modernc.org/sqlite=v1.61.0 --pin github.com/pressly/goose/v3=v3.16.0

# Fill the current directory, which must be empty
mkdir shop && cd shop && gobento new shop --arch mvc --framework nethttp --db sqlite --data sqlc --dir .

# Never ask a question (pipes and CI never get any either)
gobento new shop --arch mvc --framework nethttp --db sqlite --data sqlc --no-input

# List every flag
gobento new --help
```

See what your gobento binary supports, from the catalog built into it: the
components of each kind, the supported selections, and the Go, module,
vendored asset, npm package, and tooling versions. Add `--json` for scripts.

```sh
gobento list                              # everything
gobento list components --kind framework  # one kind, with descriptions and traits
gobento list selections --data gorm       # the supported selections that use GORM
gobento list versions --json              # version ranges and defaults as JSON
```

Generation runs `go get` and `go mod tidy`, so it needs access to the Go module
proxy; with React, Vue, or Svelte, it also runs `npm create vite` and npm,
so it needs Node.js, npm, and access to the npm registry (`--dry-run` needs
neither). gobento checks every input before writing anything, refuses non-empty
directories, and removes everything it created if a step fails or you press
Ctrl-C. After an interrupt it prints `interrupted; nothing was left behind`
and exits with status 130; the same goes for Ctrl-C or Esc at a question.
Set `ACCESSIBLE=1` for plain-text questions that work with screen readers.

Project names start with a lowercase letter and use only lowercase letters,
digits, `-`, and `_`. Names that Windows reserves for devices, such as `con`,
`nul`, `com1`, or `lpt1`, are rejected.

The generated project's README describes its API, including its error
responses (`400` for invalid JSON, `413` for bodies over 1 MiB), its database
and how to run the tests against it, how its schema evolves through goose
migrations (`make migration name=<name>` adds one), and how its data-access
code is maintained. With PostgreSQL, the database tests run when
`TEST_DATABASE_URL` names a server and are skipped otherwise, so
`go test ./...` passes anywhere.

Every project also gets its developer tooling: a `Makefile` (`make` lists the
tasks; the README gives the plain `go` command for each, for Windows), a
multi-stage `Dockerfile` that builds a static binary into a distroless,
non-root image, a GitHub Actions workflow that checks, lints, and tests every
pull request (with a PostgreSQL service when you choose PostgreSQL), and
Dependabot and golangci-lint configuration. With htmx, `make generate`
regenerates the templ code (and, with Tailwind CSS, the stylesheet) and CI
fails when it is stale. Image versions, action SHAs, and the Tailwind CLI's
checksums come from gobento's rules file, like every other version.

The reference stack (`mvc`, `nethttp`, `sqlite`, `sqlc`) generates a project
like this, with a health endpoint and one example resource that builds and
passes its own tests:

```text
shop/
├── cmd/shop/main.go       # config from env, wiring, graceful shutdown
├── internal/
│   ├── models/            # domain types and store interface
│   ├── controllers/       # router, health and items handlers, tests
│   ├── database/          # opens SQLite or PostgreSQL, applies the embedded migrations
│   │   └── dbtest/        # a fresh database for each test
│   └── store/             # sqlc queries, adapter, tests; generated code in sqlcgen/
├── .github/
│   ├── workflows/ci.yml   # tidy check, build, vet, lint, tests, image build
│   └── dependabot.yml     # updates for modules, actions, and base images
├── Dockerfile             # static build, distroless non-root runtime image
├── .dockerignore
├── Makefile               # make build, test, lint, docker-build, ...
├── .golangci.yml
├── sqlc.yaml
├── go.mod
├── go.sum
├── README.md
└── .gitignore
```

With `--arch vertical-slice`, the same components are arranged by feature:
everything about the example resource lives in one directory, and the
generated README explains how to add the next feature beside it.

```text
shop/
├── cmd/shop/main.go       # config from env, wiring, graceful shutdown
├── internal/
│   ├── items/             # the items feature: domain type and store interface
│   │   ├── itemshttp/     # router, health and items handlers, tests
│   │   └── itemsstore/    # sqlc queries, adapter, tests; generated code in sqlcgen/
│   └── platform/
│       └── database/      # opens SQLite, applies the embedded migrations
├── sqlc.yaml
└── ...                    # go.mod, go.sum, README.md, .gitignore, tooling
```

With `--arch ddd`, the domain is at the center, an application service runs
the use cases on it, and the components become adapters around them. Only
`main.go` connects the layers, and the generated README explains how to add
the next aggregate.

```text
shop/
├── cmd/shop/main.go       # config from env, wiring of every layer, graceful shutdown
├── internal/
│   ├── domain/            # Item entity, rule for item names, ItemStore port, tests
│   ├── app/               # ItemService: the item use cases, tests
│   └── adapters/
│       ├── httpapi/       # router, health and items handlers, tests
│       ├── persistence/   # sqlc queries, adapter, tests; generated code in sqlcgen/
│       └── database/      # opens SQLite, applies the embedded migrations
├── sqlc.yaml
└── ...                    # go.mod, go.sum, README.md, .gitignore, tooling
```

With `--data gorm`, `internal/store/` holds a [GORM](https://gorm.io/) store
and its test instead, there is no `sqlc.yaml`, and the tables still come only
from the database's embedded migrations (no `AutoMigrate`). Both stacks build
without cgo.

With `--frontend htmx`, the project also serves web pages: `internal/views/`
(`internal/web/` with `vertical-slice`, `internal/adapters/web/` with `ddd`)
holds [templ](https://templ.guide)
components with their generated Go code, so no templ command is needed to
build, and [htmx](https://htmx.org) 2 vendored as a static file embedded in
the binary, so the pages work offline. The page lists the items and adds one
without a reload, and the form still works without JavaScript. The JSON API
moves under `/api` (`/api/health`, `/api/items`) and is otherwise unchanged.

```text
shop/
├── cmd/shop/              # mounts the API at /api/ and the pages at /; routing test
├── internal/
│   ├── views/             # handler, pages.templ, generated pages_templ.go, tests
│   │   └── static/        # htmx.min.js and styles.css, embedded with go:embed
│   └── ...                # models, controllers, database, store as above
└── ...
```

With `--css tailwind` as well, the pages keep their markup, and the
stylesheet is compiled by [Tailwind CSS](https://tailwindcss.com) 4 from
`tailwind.css` at the project root. The compiled `styles.css` is committed,
so building needs neither Node.js nor Tailwind; `make generate` rebuilds it
with `internal/tools/tailwindcss`, a small Go program that downloads the
pinned standalone Tailwind CLI for your platform, checks its SHA-256, and
caches it.

With `--frontend react`, `vue`, or `svelte`, gobento runs Vite's official
scaffolder, [`create-vite`](https://vite.dev/guide/#scaffolding-your-first-vite-project),
to create `frontend/`, adds its own example page, API client, stylesheet,
and Vite configuration on top, and has npm record the dependencies in
`frontend/package-lock.json` (nothing is installed yet). The next steps it
prints include `npm --prefix frontend ci` and `npm --prefix frontend run build`;
`make build` runs both, and `make dev` starts the Vite dev server, which
forwards `/api` to the Go server. The web package embeds the build and
serves `index.html` for client-side routes; until the frontend is built, it
serves a page that names the build commands, so `go build` and `go test`
work without Node.js. The CI workflow and the Dockerfile build the frontend
too.

With `--css tailwind` as well, gobento adds Tailwind CSS 4 and its Vite plugin,
`@tailwindcss/vite`, to the frontend's development dependencies, adds the
plugin to `frontend/vite.config.ts`, and starts the app's stylesheet with
`@import "tailwindcss";`. Vite compiles the utility classes on every build, so
there is no separate step and no committed stylesheet.

```text
shop/
├── cmd/shop/              # mounts the API at /api/ and the app at /; routing test
├── frontend/              # created by create-vite; gobento adds vite.config.ts,
│   │                      # package-lock.json (from npm), and in src/:
│   └── src/               # App.tsx (App.vue, App.svelte), api.ts, index.css
├── internal/
│   ├── views/             # handler embedding dist/app (the Vite build), tests
│   └── ...                # models, controllers, database, store as above
└── ...
```

## How it works

```mermaid
flowchart LR
    A[Your selection] --> B[Version rules]
    B --> C["Composition<br/>(slots and contracts)"]
    C --> D[Plan in memory]
    D --> E[Go toolchain]
    E --> F[Your project]
```

- **Validate first.** Every input problem is reported at once, before anything
  is written to disk.
- **Resolve with Go itself.** The plan is written to a temporary directory, and
  the Go toolchain fetches the exact versions you chose. gobento then checks
  that nothing was raised behind your back.
- **Use the official scaffolder.** Where a framework has one, such as
  `create-vite` for React, Vue, and Svelte, gobento runs it at the version in
  its rules and adds only its own few files, instead of keeping a copy of the
  framework's templates.
- **Leave nothing behind.** gobento only fills a new or empty directory, and on
  any failure or Ctrl-C it cleans up after itself.
- **Compose, never copy.** Components fill an architecture's slots, and a base
  layer adds the tooling to every selection; components contribute to it
  (for example the PostgreSQL service in CI), so there are no per-combination
  templates.

## Roadmap

- [x] First slice: MVC, `net/http`, SQLite, and sqlc (v0.1.0)
- [x] Interactive prompts
- [x] More frameworks: gin, chi
- [x] PostgreSQL
- [x] GORM
- [x] Frontends: htmx + templ
- [x] Frontends: React, Vue, and Svelte via Vite
- [x] Tailwind CSS
- [x] More architectures: vertical slice
- [x] More architectures: DDD
- [x] Releases with prebuilt binaries via GoReleaser (v0.1.0)

Have an idea? Open a
[feature request](https://github.com/Tales-of-zuna/gobento/issues/new?template=feature_request.yml)
or a
[component request](https://github.com/Tales-of-zuna/gobento/issues/new?template=component_request.yml).

## Contributing

Contributions of every size are welcome. [CONTRIBUTING.md](CONTRIBUTING.md)
covers the development setup, the OpenSpec workflow, and the pull request
process. Please follow the [Code of Conduct](CODE_OF_CONDUCT.md), and see
[SUPPORT.md](SUPPORT.md) if you have a question.

## Security

Please do not report vulnerabilities in public issues. See
[SECURITY.md](SECURITY.md) for how to report them privately.

## License

gobento is released under the [MIT License](LICENSE).

## Acknowledgements

gobento is inspired by [go-blueprint](https://github.com/melkeydev/go-blueprint),
which showed how much a good project generator helps Go developers get started.
Thank you to its authors and contributors.
