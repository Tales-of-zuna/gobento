# Tasks

## 1. Launcher

- [x] 1.1 Add `npm/gobento/` with `package.json` (exact `optionalDependencies`, `repository`, `license`, `engines`, no scripts) and the launcher; verify that arguments and exit statuses pass through
- [x] 1.2 Add the messages for an unsupported platform, a missing platform package, and a binary that does not start, with unit tests for each
- [x] 1.3 Write `npm/gobento/README.md` for npmjs.com, including the Go requirement; verify every command in it against the packed launcher

## 2. Packaging

- [x] 2.1 Add `npmrelease pack`, which takes a tag or a GoReleaser output directory, checks `checksums.txt`, and writes the seven tarballs; unit tests for a wrong checksum, a missing archive, and an invalid tag
- [x] 2.2 Set the binaries to 0755 in the tarballs whatever their mode in the archive, with a unit test
- [x] 2.3 Document packing and the npm tests in `CONTRIBUTING.md`, and add `make npm-test`; verify the commands as written

## 3. CI tests

- [x] 3.1 Add the reusable workflow `npm-test.yml`, which packs a snapshot or a release, and call it from `ci.yml`
- [x] 3.2 Add `npx` tests for Linux, macOS, and Windows: version, generated project, exit statuses, no Go on `PATH`, missing platform package
- [x] 3.3 Add interactive tests in a real terminal: questions, Ctrl-C at a question, Ctrl-C during generation with nothing left behind
- [x] 3.4 Run the Linux binary in an Alpine container
- [x] 3.5 Cover `npm/` in `.github/dependabot.yml`
- [ ] 3.6 See the tests pass on macOS and Windows in CI

## 4. Publishing

- [x] 4.1 Add `npmrelease publish`: the publish order, the comparison with the registry, and the wait before `gobento`; unit tests against a local registry that a second run finishes a partial publish and that different files stop it
- [x] 4.2 Add `npm-publish.yml`: `workflow_dispatch` on a tag with `dry-run`, the tests without `id-token`, and a `publish` job in the `npm` environment
- [x] 4.3 Start it from `release.yml` on the new tag, only when `NPM_PUBLISH_ENABLED` is `true`
- [x] 4.4 Document the first publish, the trusted publishers, the settings, and recovery in `docs/maintainers.md`; verify the `npm trust` flags with `npm trust github --help`

## 5. User documentation (merge after the first publish)

- [ ] 5.1 Add `npx gobento@latest` to `README.md`, `installation.mdx`, `quick-start.mdx`, `index.mdx`, and the environment section of `cli/new.mdx`, stating that Go is still required; verify commands and output against the packed launcher
- [ ] 5.2 Run the website checks

## 6. Verification

- [x] 6.1 `make lint test`, actionlint, and the npm tests on Linux
- [x] 6.2 `openspec validate npm-distribution --strict`

## 7. Release (maintainer)

- [ ] 7.1 `npm login` and the first publish of the seven packages at v0.2.0; verify `npx gobento@latest --version` on a clean machine
- [ ] 7.2 Create the `npm` environment with a required reviewer and a `v*` tag rule
- [ ] 7.3 At most 2 days before the next release, add the trusted publishers and set `NPM_PUBLISH_ENABLED`; release, approve, and verify provenance with `npm audit signatures`
- [ ] 7.4 Disallow tokens on all seven packages
