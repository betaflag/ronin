## ADDED Requirements

### Requirement: Startup splash screen
The TUI SHALL display a splash screen on launch before transitioning to the dashboard. The splash SHALL show the ASCII RONIN banner centered on screen, with "v0.1.0" and "SYSTEM ONLINE" text below it, rendered in neon green.

#### Scenario: Normal startup
- **WHEN** the TUI launches
- **THEN** it SHALL display the splash screen for 2 seconds, then automatically transition to the dashboard

#### Scenario: Skip splash
- **WHEN** the user presses any key during the splash screen
- **THEN** the TUI SHALL immediately transition to the dashboard

#### Scenario: Small terminal
- **WHEN** the terminal width is less than 60 columns
- **THEN** the splash SHALL display "RONIN" as plain text instead of the ASCII art banner
