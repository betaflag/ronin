## ADDED Requirements

### Requirement: Dismiss offline agent
The dashboard SHALL allow the user to dismiss an offline agent by pressing `d` when the agent is selected. Online agents SHALL NOT be dismissable. The dismiss action SHALL remove the agent from the server registry and update the dashboard immediately.

#### Scenario: Dismiss offline agent
- **WHEN** the user selects an offline agent and presses `d`
- **THEN** the agent SHALL be removed from the registry and disappear from the dashboard table

#### Scenario: Dismiss online agent blocked
- **WHEN** the user selects an online agent and presses `d`
- **THEN** nothing SHALL happen (the agent remains in the table)

### Requirement: Updated key hints footer
The dashboard footer SHALL include the dismiss keybind: `[Enter] Detail  [s] Shell  [f] Files  [a] Alerts  [d] Dismiss  [q] Quit`

#### Scenario: Footer shows dismiss hint
- **WHEN** the dashboard is displayed
- **THEN** the footer SHALL include `[d] Dismiss` among the key hints
