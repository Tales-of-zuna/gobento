## ADDED Requirements

### Requirement: Installation guide covers npx
The installation guide SHALL describe running gobento with `npx`, next to
`go install` and the prebuilt binaries. It SHALL state the Node.js requirement
of `npx` and that generating a project still needs Go.

#### Scenario: Visitor with Node.js
- **WHEN** a visitor opens the installation guide
- **THEN** it shows the `npx gobento@latest` command, its Node.js requirement, and that Go must be on `PATH` to generate a project
