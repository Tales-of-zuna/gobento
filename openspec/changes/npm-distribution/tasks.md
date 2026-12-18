# Tasks

## 1. Launcher

- [ ] 1.1 Add `npm/gobento/` with `package.json` (exact `optionalDependencies`, `repository`, `license`, `engines`, no scripts) and `bin/gobento.js`; verify statuses 0, 1, and 130 pass through
- [ ] 1.2 Add the messages for an unsupported platform, a missing platform package, and a binary that does not start, with unit tests for each
- [ ] 1.3 Write `npm/README.md` for npmjs.com, including the Go requirement; verify every command in it against the packed launcher

## 2. Packaging

- [ ] 2.1 Add `internal/tools/npmpack`: check `checksums.txt`, extract the binaries, write the seven packages, run `npm pack`; unit tests for a wrong checksum, a missing archive, and an invalid version
- [ ] 2.2 Set the binaries to 0755 and check the mode inside each tarball; test that a 0644 binary is refused
- [ ] 2.3 Document `npmpack` and how to run the npm tests in `CONTRIBUTING.md`; verify the commands as written

## 3. CI tests

- [ ] 3.1 Add a CI job that packs a GoReleaser snapshot and uploads the tarballs
- [ ] 3.2 Add `npx` tests on Linux, macOS, and Windows: version, generated project, exit statuses, no Go on `PATH`, missing platform package
- [ ] 3.3 Add interactive tests with `node-pty` on the three systems: questions, Ctrl-C at a question, Ctrl-C during generation with nothing left behind
- [ ] 3.4 Run the Linux binary in an Alpine container
- [ ] 3.5 Cover `npm/` in `.github/dependabot.yml`

## 4. Publishing

- [ ] 4.1 Add `.github/workflows/npm-publish.yml`: `workflow_dispatch` with `dry-run`, a build-and-test job without `id-token`, and a `publish` job in the `npm` environment
- [ ] 4.2 Implement the publish order, the registry check before each package, and the wait before `gobento`; test against a local registry that a second run finishes a partial publish and that different files stop it
- [ ] 4.3 Start the workflow from `release.yml` on the new tag after GoReleaser succeeds
- [ ] 4.4 Document the first publish, the trusted publishers, the `npm` environment, releases, and recovery in `docs/maintainers.md`; verify each command's flags with `npm help`

## 5. User documentation

- [ ] 5.1 Add `npx gobento@latest` to `README.md`, `installation.mdx`, `quick-start.mdx`, `index.mdx`, and the environment section of `cli/new.mdx`, stating that Go is still required; verify commands and output against the packed launcher
- [ ] 5.2 Update the website tests that check install commands

## 6. Verification

- [ ] 6.1 `make lint test`, the website checks, and a green CI run on all three systems
- [ ] 6.2 `openspec validate npm-distribution --strict`

## 7. Release (maintainer; needs explicit approval before each publish)

- [ ] 7.1 Create the `npm` environment with a required reviewer and a `v*` tag rule
- [ ] 7.2 Maintainer runs `npm login` and the first publish of the seven packages; verify `npx gobento@latest --version` on a clean machine
- [ ] 7.3 At most 2 days before the next release, maintainer adds the trusted publishers; release, approve, and verify provenance with `npm audit signatures`
- [ ] 7.4 Maintainer disallows tokens on all seven packages
