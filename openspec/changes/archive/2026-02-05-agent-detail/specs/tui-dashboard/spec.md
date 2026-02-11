## MODIFIED Requirements

### Requirement: Table navigation
The user SHALL be able to navigate the agent table using:
- `j` or `↓`: Move selection down
- `k` or `↑`: Move selection up
- `Enter`: Open detail view for the selected agent

The selected row SHALL be visually highlighted.

#### Scenario: Navigate with j/k
- **WHEN** the user presses `j`
- **THEN** the selection SHALL move down one row (wrapping to top at bottom)

#### Scenario: Navigate with arrow keys
- **WHEN** the user presses `↓`
- **THEN** the selection SHALL move down one row (same behavior as `j`)

#### Scenario: Enter opens agent detail
- **WHEN** the user presses `Enter` with an agent selected
- **THEN** the TUI SHALL switch to the agent detail view for that agent
