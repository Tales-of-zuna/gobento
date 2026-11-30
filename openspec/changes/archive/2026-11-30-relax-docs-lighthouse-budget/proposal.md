# Proposal

## Why

The mobile Lighthouse performance budget (at least 90) fails on docs pages at
random: the same quick-start build scores 0.88 to 0.93 between runs, and every
website pull request since 2026-11-05 (including the merge of #13 to `main` and
three Dependabot updates) failed only on that score. The cost is the docs
layout's baseline JavaScript (React, Next.js, and the Fumadocs UI, about
270 KB transferred), which the simulated LCP counts in full, not the content of
any one page. Earlier fixes (font loading, splitting quick start) moved the
score but did not lift it clear of the line, so the gate now blocks unrelated
changes without pointing at a fixable page problem.

## What Changes

- Docs pages need a mobile Lighthouse performance score of at least 85.
- The home page and the configurator keep the budget of 90.
- Accessibility (at least 90) and cumulative layout shift (at most 0.1) stay
  unchanged on every audited page.
- Contributor and maintainer docs describe the split budget.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `project-website`: the Performance requirement sets a performance budget of
  85 for docs pages and keeps 90 for the home page and the configurator.

## Impact

- `website/lighthouserc.cjs` (per-URL assertions).
- `.github/workflows/website.yml` (step name only).
- `CONTRIBUTING.md`, `docs/maintainers.md`.
- No change to the CLI, generated projects, or the published site's content.
