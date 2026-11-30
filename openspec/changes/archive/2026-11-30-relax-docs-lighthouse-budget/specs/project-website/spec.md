## MODIFIED Requirements

### Requirement: Performance
The home page SHALL render its text content before loading the 3D scene. In a
mobile Lighthouse audit, the home page and the configurator SHALL each score at
least 90 for performance, and a docs page SHALL score at least 85 for
performance. The home, configurator, and a docs page SHALL each score at least
90 for accessibility. Loading web fonts SHALL NOT move content that is already
on screen.

#### Scenario: Lighthouse budget
- **WHEN** Lighthouse runs in mobile mode against the home, configurator, and a docs page
- **THEN** the home page and the configurator each score at least 90 for performance
- **AND** the docs page scores at least 85 for performance
- **AND** each page scores at least 90 for accessibility

#### Scenario: Stable layout while fonts load
- **WHEN** Lighthouse runs in mobile mode against the home, configurator, and a docs page whose opening text contains inline code
- **THEN** each page's cumulative layout shift is at most 0.1
