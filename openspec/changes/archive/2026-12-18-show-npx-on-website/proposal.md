## Why

`npx gobento@latest` runs gobento without installing it, but only the docs say so. The quick-start command on the home page and the command from the configurator both fail for a visitor who has not installed gobento.

## What Changes

- The home page's quick-start command runs with `npx gobento@latest`, and the note under it says that this needs Node.js and Go. The links to the installation guide and the binaries stay.
- The configurator gets a "Run with npx, no install" checkbox, off by default, that shows and copies the same command for npx. It is not part of a shared link, because it is about the visitor's machine and not the project.

## Capabilities

### Modified Capabilities

- `project-website`: the quick start works without an install.
- `website-configurator`: the command can be shown for npx.

## Impact

- Code: `website/components/home`, `website/components/configurator`, `website/lib/command`.
- Documentation: `website/content/docs/getting-started/quick-start.mdx` names the checkbox. The README and the installation page already cover npx.
