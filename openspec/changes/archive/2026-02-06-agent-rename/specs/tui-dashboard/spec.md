## MODIFIED Requirements

### Requirement: Fleet dashboard table
The dashboard SHALL display a table of all registered agents with columns:
- HOST (display name: alias if set, otherwise hostname)
- OS
- LOCATION
- CPU (mini bar)
- MEM (mini bar)
- DISK (mini bar)
- STATUS (● online, ○ offline, ▲ alert)

The table SHALL sort agents with online agents first, then alphabetically by display name.

#### Scenario: Agents appear in table
- **WHEN** agents are connected and sending heartbeats
- **THEN** each agent SHALL appear as a row in the fleet table with its display name and mini bar metrics

#### Scenario: No agents connected
- **WHEN** no agents are registered
- **THEN** the dashboard SHALL display an empty table with a message indicating no agents are connected

#### Scenario: Agent goes offline
- **WHEN** an agent's status changes to offline
- **THEN** its row SHALL show `○` status and metric bars SHALL display as `—` (dash)

#### Scenario: Agent with no geo data
- **WHEN** an agent has empty city and country fields
- **THEN** the LOCATION column SHALL display `—`

### Requirement: Key hints footer
The dashboard SHALL display a footer showing available key bindings: `[Enter] Detail  [s] Shell  [f] Files  [a] Alerts  [d] Dismiss  [r] Rename  [m] Matrix  [q] Quit`

#### Scenario: Footer is always visible
- **WHEN** the dashboard is displayed
- **THEN** the footer with key hints SHALL be visible at the bottom of the screen

## ADDED Requirements

### Requirement: Rename text input mode
The user SHALL be able to press `r` on a selected agent in the dashboard to enter rename mode. In rename mode, the footer bar SHALL transform into a text input pre-filled with the current display name. The user SHALL press Enter to confirm the rename or Esc to cancel. While in rename mode, all other keybindings SHALL be disabled.

#### Scenario: Enter rename mode
- **WHEN** the user presses `r` with an agent selected
- **THEN** the footer SHALL display a text input pre-filled with the current display name (alias or hostname)

#### Scenario: Confirm rename
- **WHEN** the user types a new name and presses Enter
- **THEN** the alias SHALL be saved and the dashboard SHALL immediately display the new name

#### Scenario: Cancel rename
- **WHEN** the user presses Esc during rename
- **THEN** the rename SHALL be cancelled and the footer SHALL return to normal key hints

#### Scenario: Empty rename clears alias
- **WHEN** the user clears the text input and presses Enter
- **THEN** the alias SHALL be deleted and the agent SHALL display its hostname
