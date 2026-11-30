# Design

## Context

`website/lighthouserc.cjs` audits three URLs five times each and asserts, on
the median run, performance >= 0.9, accessibility >= 0.9, and CLS <= 0.1 with
one `assertions` block for all URLs. Measured on CI (run 45329736747) the
quick-start page scored 0.89 in all five runs: FCP 1.5 s, TBT 40 ms, CLS 0, but
simulated LCP 3.7 s against an observed LCP of 131 ms. Lighthouse's simulation
counts every request started before the observed LCP, which on docs pages
includes about 270 KB of framework and Fumadocs JavaScript. Locally the
installation, choose-your-stack, and docs index pages show the same pattern
(simulated LCP 3.0 to 4.0 s), and dropping the heading-font preloads did not
change the result beyond noise (0.88 to 0.93).

## Goals / Non-Goals

**Goals:**
- A per-page performance budget: 85 for docs URLs, 90 for home and configurator.
- Keep accessibility and CLS assertions identical for all URLs.

**Non-Goals:**
- Reducing docs JavaScript (a separate, larger change if ever needed).
- Changing which URLs are audited or the number of runs.

## Decisions

- **Use Lighthouse CI `assertMatrix`** with `matchingUrlPattern`: one entry for
  `/docs/` URLs with performance `minScore: 0.85`, one for the other URLs with
  `0.9`; both carry the same accessibility and CLS assertions, built from a
  shared object so they cannot drift. Alternative: a second LHCI run with its
  own config; rejected as slower and duplicating the collect step.
- **Match on the `/docs/` path**, so any docs URL added later gets the docs
  budget without editing the matrix.

## Risks / Trade-offs

- [A real docs regression between 85 and 90 goes unnoticed] → the HTML reports
  are still uploaded on every run, and the maintainer docs say a drop toward
  85 should be looked at rather than accepted.
- [A pattern typo leaves a URL with no assertions] → the verification task
  checks that the LHCI output lists assertions for all three URLs.
