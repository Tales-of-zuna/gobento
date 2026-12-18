# gobento

Generate Go projects from the stack you choose: architecture, HTTP framework,
database, data access, and optionally a frontend and a CSS framework, with
compatible versions and proven builds.

```sh
npx gobento@latest new
```

In a terminal, gobento asks for what it needs. To pass everything as flags:

```sh
npx gobento@latest new shop --module example.com/shop --arch mvc --framework nethttp --db sqlite --data sqlc
```

## Requirements

- **[Go](https://go.dev/dl/) 1.26 or newer** on your `PATH`. gobento uses it to
  fetch the dependencies of the project it generates. `gobento list` and
  `gobento new --dry-run` work without it.
- Node.js 18 or newer to run this package; v22.12.0 or newer for projects with
  a React, Vue, or Svelte frontend.
- Linux, macOS, or Windows, on x64 or arm64.

## How it works

This package is a small launcher. The gobento binary for your machine comes
from one of its optional dependencies, such as `@zunadev/gobento-linux-x64`,
and is the same file as in the
[GitHub release](https://github.com/Tales-of-zuna/gobento/releases) with the
same version. Nothing runs at install time.

## Documentation

See the [gobento website](https://tales-of-zuna.github.io/gobento/) for the
guides, and [GitHub](https://github.com/Tales-of-zuna/gobento) for the source
and issues.
