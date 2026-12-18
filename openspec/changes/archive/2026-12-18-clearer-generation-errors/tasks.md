# Tasks

## 1. Errors

- [x] 1.1 Lead go and npm network failures with the cause and the setting to check, keeping the command and its output; tests with the fake go and npm
- [x] 1.2 Say what to do when the target is a file or its parent is missing; tests

## 2. Documentation

- [x] 2.1 Update the error descriptions in `website/content/docs/cli/new.mdx`, checked against the output of a built binary
- [x] 2.2 Show how to put Go's bin directory on `PATH` in `README.md` and the installation page

## 3. Verification

- [x] 3.1 Reproduce the failures with a built binary; run `go test ./...`, golangci-lint, the website checks, and `openspec validate --strict`
