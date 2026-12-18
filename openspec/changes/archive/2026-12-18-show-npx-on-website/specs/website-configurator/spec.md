## ADDED Requirements

### Requirement: Run with npx
The configurator SHALL offer to show the command for `npx gobento@latest`
instead of an installed `gobento`, with the same arguments, and SHALL say that
this needs Node.js and Go. The choice SHALL NOT change the shared link.

#### Scenario: Switching to npx
- **WHEN** the visitor turns on "Run with npx, no install"
- **THEN** the displayed and copied command starts with `npx gobento@latest new` and keeps every argument, and the page's address stays the same

#### Scenario: Default
- **WHEN** a visitor opens the configurator or a shared link
- **THEN** the command starts with `gobento new`
