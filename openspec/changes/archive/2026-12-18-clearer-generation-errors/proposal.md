# Proposal

## Why

When the network is down, `gobento new` reports the exact `go get` or `npm
create` command that failed first, and the cause only in the raw output below
it: for npm, after a dozen lines of stack trace. Nothing says what to do. Two
target directory errors also name the problem without a way out, unlike the
one for a directory that is not empty. Part of the pre-1.0 review (#24).

## What Changes

- A go or npm failure caused by the network starts with a line that says so
  and names the setting to check (`GOPROXY`, or npm's `registry`). The failed
  command and its full output follow, as before.
- A target that is a file, or whose parent directory is missing, is reported
  with what to do about it.

Out of scope: other go and npm failures, and the errors for a missing `go`,
`node` or `npm` command or a directory that is not empty, which already say
what to do. Exit codes do not change.

## Capabilities

### New Capabilities
<!-- None. -->

### Modified Capabilities
- `project-generation`: *Output location* says what its errors contain, and
  a new requirement, *Network failures name the cause*, covers go and npm.

## Impact

- Code: `internal/generate` and its tests.
- Documentation updated in the same change:
  `website/content/docs/cli/new.mdx` (error tables), and, for the install
  part of the review, `README.md` and
  `website/content/docs/getting-started/installation.mdx` (how to put Go's
  bin directory on `PATH`).
