# Tasks

## 1. Per-page budget

- [x] 1.1 Replace the single `assertions` block in `website/lighthouserc.cjs` with an `assertMatrix`: docs URLs (`/docs/`) need performance >= 0.85, other URLs >= 0.9, all share accessibility >= 0.9 and CLS <= 0.1 (median run); verify with `node -e` that the config loads and each audited URL matches exactly one entry
- [x] 1.2 Rename the workflow step in `.github/workflows/website.yml` to state the split budget; verify with `actionlint`
- [x] 1.3 Update `CONTRIBUTING.md` and `docs/maintainers.md` to describe the 85/90 split and keep the "fix the page rather than lower the budget" guidance; verify the documented `npx --yes @lhci/cli@0.15.1 autorun` command against the pinned `LHCI_VERSION`
- [x] 1.4 Run `npx --yes @lhci/cli@0.15.1 autorun` locally after `pnpm build` and confirm the output asserts against all three URLs; run `npx prettier --check .` in `website/` and `openspec validate --specs --strict`

## 2. CI

- [x] 2.1 Push the branch and confirm the `lighthouse` job passes on the pull request

## Workflow follow-up

- Archive the change after the pull request's checks pass.
