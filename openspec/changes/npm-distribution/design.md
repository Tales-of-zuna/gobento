# Design

## Context

`.github/workflows/release.yml` runs release-please on every push to `main`.
When its pull request is merged, the `goreleaser` job uploads six archives
(linux, darwin, windows; amd64, arm64) and `checksums.txt` to the GitHub
release. The binaries are built with `CGO_ENABLED=0`.

The binary already behaves well when Go is missing. The v0.1.0 release binary,
run with an empty `PATH`, prints this and exits with status 1:

```text
gobento: cannot create "shop":
  - go command not found: exec: "go": executable file not found in $PATH; install Go from https://go.dev/dl/ and make sure go is on your PATH
```

The documents below were read on 2026-12-18:

| Topic | Source |
|---|---|
| Trusted publishing | <https://docs.npmjs.com/trusted-publishers> |
| `npm trust` | <https://docs.npmjs.com/cli/v11/commands/npm-trust> |
| Staged publishing | <https://docs.npmjs.com/staged-publishing> |
| Provenance | <https://docs.npmjs.com/generating-provenance-statements> |
| 2FA for publishing | <https://docs.npmjs.com/requiring-2fa-for-package-publishing-and-settings-modification> |
| Scoped public packages | <https://docs.npmjs.com/creating-and-publishing-scoped-public-packages> |
| Unpublishing | <https://docs.npmjs.com/policies/unpublish> |
| `GITHUB_TOKEN` and workflow triggers | <https://docs.github.com/en/actions/concepts/security/github_token> |
| Environments | <https://docs.github.com/en/actions/reference/workflows-and-actions/deployments-and-environments> |
| Artifact file permissions | <https://github.com/actions/upload-artifact#permission-loss> |

What they say that shapes this design:

- Trusted publishing needs npm 11.5.1 and Node.js 22.14.0 or newer, a
  GitHub-hosted runner, and `id-token: write`.
- `npm trust` needs npm 11.15.0 or newer and account 2FA, and **the package
  must already exist**. There is no way to register a publisher beforehand.
- A new trusted publisher **expires unless it publishes successfully within 2
  days**. Its fields cannot be edited, only deleted and created again.
- A trusted publisher created after 2026-09-03 may only run
  `npm stage publish` unless `npm publish` is allowed explicitly.
- Provenance is generated automatically when a public package is published
  through trusted publishing from a public repository. `package.json` must
  name that repository, with the same case.
- A scoped package is private by default; the first publish needs
  `--access public`.
- A published name and version can never be used again, even after unpublish.

## Goals / Non-Goals

**Goals:**

- `npx gobento` behaves like the release binary: same output, questions, exit
  status, and cleanup after Ctrl-C.
- What npm serves is byte for byte the binary in the GitHub release.
- No long-lived npm credential exists in the repository or its settings.
- A publish that stops halfway can be finished by running it again.

**Non-Goals:**

- Running without Go, or bundling a Go toolchain.
- Publishing every past version to npm.

## Decisions

### D1: One launcher package and six platform packages

| Package | GoReleaser archive | `os` | `cpu` |
|---|---|---|---|
| `@zunadev/gobento-linux-x64` | `linux_amd64.tar.gz` | `linux` | `x64` |
| `@zunadev/gobento-linux-arm64` | `linux_arm64.tar.gz` | `linux` | `arm64` |
| `@zunadev/gobento-darwin-x64` | `darwin_amd64.tar.gz` | `darwin` | `x64` |
| `@zunadev/gobento-darwin-arm64` | `darwin_arm64.tar.gz` | `darwin` | `arm64` |
| `@zunadev/gobento-win32-x64` | `windows_amd64.zip` | `win32` | `x64` |
| `@zunadev/gobento-win32-arm64` | `windows_arm64.zip` | `win32` | `arm64` |

The suffix is `process.platform` and `process.arch`, so the launcher computes
the name instead of keeping a second table. Each platform package holds
`bin/gobento` (`bin/gobento.exe` on Windows), `LICENSE`, and a short README. It
declares no `bin`, so it never competes with the launcher for the command
name. `gobento` pins all six at its own exact version.

There is no `libc` field: the binaries are static, and the v0.1.0 binary runs
on Alpine Linux, which uses musl.

Alternatives: a `postinstall` download is blocked by `--ignore-scripts` and by
many companies, and hides the binary from npm's integrity checks. One package
with all six binaries makes every user download about 35 MB instead of 6 MB.

### D2: A launcher without dependencies

`npm/gobento/bin/gobento.js` is CommonJS without dependencies. It resolves the
platform package with `require.resolve`, starts the binary with
`child_process.spawn`, the arguments as given, and `stdio: 'inherit'`, and then
exits with the binary's status.

- **Ctrl-C.** The terminal sends SIGINT to the launcher and the binary alike.
  The launcher ignores its own copy and waits, so the binary can remove what it
  created and exit with 130. While a question is open the terminal is in raw
  mode, and the binary reads Ctrl-C as a key press.
- **SIGTERM and SIGHUP** are sent to the launcher only, so it forwards them.
- **Killed binary.** When a signal ends the binary, the launcher exits with 128
  plus the signal number.
- **Cannot start.** When the binary exists but does not start, for example
  because its executable bit is gone, the launcher prints the path and the
  system error, and exits with 1.

`spawnSync` would block the event loop, so the launcher could not forward
signals.

A prototype confirmed this on Linux with a pseudo-terminal: `npx` with the
packed tarballs showed the questions, and Ctrl-C exited with 130 and printed
`interrupted; nothing was left behind`. Statuses 0 and 1 passed through, and
SIGTERM to the launcher exited with 130. SIGTERM to the `npx` process ends npx
itself, which the launcher cannot change. macOS and Windows are still to be
proven by the CI job in D6.

### D3: Clear messages when the binary cannot be found

`optionalDependencies` fail silently by design, so the launcher explains the
two cases and exits with 1:

- **Unsupported platform**: names the platform, lists the supported ones, and
  points to `go install`.
- **Missing platform package**: names it, gives the likely causes
  (`--omit=optional`, `optional=false` in `.npmrc`, or a `node_modules` copied
  from another platform), and says to install again with
  `--include=optional`.

The launcher does not check for Go. The binary already does, with the message
above, and only when it needs Go: `--version`, `list`, and `--dry-run` work
without it.

### D4: Tarballs are built from the release archives

`internal/tools/npmpack` is a Go program, like the repository's other tools. It
takes a directory with the GoReleaser archives and `checksums.txt` and a
version. It checks every archive's SHA-256, extracts the binary, writes the
package directories, and runs `npm pack`. It fails when an archive is missing.

It sets mode 0755 on every binary and reads the mode back from the finished
tarball. Both matter: npm fixes the mode of files named in `bin` only, which
the platform packages do not have, and a test showed that `npm pack` keeps a
0644 binary at 0644, which would not start. GitHub artifacts also drop modes,
so jobs exchange the `.tgz` files, which keep them inside.

The version is the tag without `v`. The program refuses one that is not valid
semver. A version with a prerelease part is published under the `next`
dist-tag, all others under `latest`.

### D5: A separate publish workflow, started by the release

`npm-publish.yml` has one trigger, `workflow_dispatch`, and runs on a tag. After
GoReleaser succeeds, a job in `release.yml` starts it with
`gh workflow run npm-publish.yml --ref <tag>`. GitHub does not start workflows
from events made with `GITHUB_TOKEN`, but `workflow_dispatch` is an exception.
That job needs `actions: write` and nothing else.

- Running on the tag makes the provenance point at the released commit.
- npm ties a trusted publisher to one workflow file. A separate file means
  `release.yml`, which can write to the repository, cannot publish to npm.
- Recovery is the same action as a release: run the workflow again on the tag.

The `publish` job uses the GitHub environment `npm`, limited to `v*` tags and
with the maintainer as required reviewer. Every publish therefore waits for
approval. The trusted publisher names this environment as well, so a run
outside it is refused by npm. The job has `contents: read` and
`id-token: write`, installs no dependencies, and uses no cache. Building and
testing the tarballs happens in an earlier job without `id-token`.

Alternatives: `npm stage publish`, with approval on npmjs.com, gives the
strongest protection, because even a compromised workflow cannot release. It
also needs seven approvals per release in the right order, or the batch screen,
which npm says is still rolling out. It can replace the environment approval
later without changing the packages. Publishing from a job in `release.yml`
would make a retry run through release-please again.

### D6: Publish order, retries, and recovery

The workflow publishes the six platform packages, waits until the registry
serves all six, and then publishes `gobento`. `npx gobento` therefore never
sees a version whose binaries are missing, and `latest` keeps pointing to the
previous release until the last step.

Before each publish it asks the registry for that name and version:

- **Not there**: publish it.
- **There, with the same files**: skip it.
- **There, with other files**: stop with an error.

Running the workflow again on the same tag finishes a partial publish. If a
version is broken, it is deprecated with `npm deprecate` and a new patch
release is made. Versions are not unpublished, because npm never accepts the
same version again.

### D7: Tests run the packed tarballs

A CI job builds a GoReleaser snapshot, packs it with `npmpack`, and uploads the
`.tgz` files. Jobs on Linux, macOS, and Windows then run:

```sh
npx --yes --package ./<platform>.tgz --package ./gobento.tgz -- gobento --version
```

Naming both tarballs lets npx use the platform package before it exists on the
registry. The tests cover the version, a generated project, statuses 0, 1, and
130, the questions, Ctrl-C at a question and during generation, no Go on
`PATH`, and a missing platform package.

The interactive tests use `node-pty`, which supports Unix pseudo-terminals and
Windows ConPTY. It is a development dependency of the tests with a lockfile,
and is never published. The terminal needs a real size: with 0 columns and 0
rows, the form draws nothing.

### D8: The first publish is manual

Because a trusted publisher needs an existing package and expires after 2 days
without a publish, the order matters. `docs/maintainers.md` gives these steps:

1. Run `npm-publish.yml` on the tag with `dry-run`, which builds and tests the
   tarballs and stops before publishing. Download them.
2. The maintainer runs `npm login` with 2FA, then
   `npm publish <file>.tgz --access public` for the six platform packages, and
   last for `gobento`.
3. Shortly before the **next** release, at most 2 days, the maintainer adds the
   trusted publisher to each package:

   ```sh
   npm trust github <package> --repo Tales-of-zuna/gobento \
     --file npm-publish.yml --env npm --allow-publish
   ```

4. Merge the release pull request and approve the `npm` environment. This
   first automated publish makes the trusted publishers permanent.
5. Set every package to "Require two-factor authentication and disallow
   tokens".

Credentials stay between the maintainer and npm. No script, workflow, or
contributor asks for a password, a one-time code, or a token.

The workflow has to be on the tag it runs on, so the first version is the
release that contains this change. It carries no provenance, because npm only
generates it in a supported CI. The next release is the first with provenance.

## Risks / Trade-offs

- **The name `gobento` may be refused.** It is free today (the registry returns
  404), and it differs from existing names by more than punctuation, which is
  the [published rule](https://blog.npmjs.org/post/168978377570/new-package-moniker-rules.html).
  Users [report](https://github.com/orgs/community/discussions/205030) a wider,
  undocumented similarity check that runs only on a real publish, and `bento`
  exists. If npm refuses the name, the launcher becomes `@zunadev/gobento`, run
  with `npx @zunadev/gobento`; nothing else changes.
- **The name may be taken before the first publish.** Publishing an empty
  package to hold it is not an option: npm's
  [policy](https://docs.npmjs.com/policies/disputes) forbids publishing only to
  reserve a name.
- **Seven packages per release** can fail halfway → D6 makes a second run safe
  and publishes the launcher last.
- **npm's rules change often.** Two limits in this design are from 2026 →
  `docs/maintainers.md` links the npm pages instead of copying their details.
- **Two package managers for one tool.** `npx` may run an older cached version →
  the docs use `npx gobento@latest`.

## Open Questions

- Is approval through the GitHub `npm` environment enough, or should every
  release also be approved on npmjs.com with staged publishing (D5)?
- Is `@zunadev/gobento` acceptable if npm refuses `gobento`?
