### Requirement: Matrix rain animation view
The TUI SHALL provide a Matrix digital rain screensaver view. The view SHALL render falling columns of characters across the full terminal width and height. Each column SHALL operate independently with its own speed, trail length, and character content.

#### Scenario: Screensaver renders rain columns
- **WHEN** the screensaver view is active
- **THEN** the TUI SHALL display animated columns of falling characters with varying speeds and trail lengths across the terminal

#### Scenario: Screensaver fills terminal
- **WHEN** the screensaver view is active
- **THEN** the rain animation SHALL fill the entire terminal width and height with no borders, panels, or chrome

### Requirement: Rain column model
Each rain column SHALL have: a head position (current row), a speed (1-3 rows per animation tick), a trail length (8-20 characters), and a character buffer. When a column's head reaches the bottom of the terminal, it SHALL respawn at the top after a random delay (0-15 ticks). Approximately 40-60% of columns SHALL be active at any given time.

#### Scenario: Column reaches bottom
- **WHEN** a rain column's head position exceeds the terminal height
- **THEN** the column SHALL deactivate and respawn at the top after a random delay

#### Scenario: Column density
- **WHEN** the screensaver is rendering
- **THEN** approximately 40-60% of terminal columns SHALL have active rain streams at any time

### Requirement: Character set
Rain characters SHALL be drawn from half-width katakana (U+FF66–U+FF9D) and ASCII digits (0-9). Characters within the trail SHALL randomly mutate (change to a different random character) on each animation tick with a ~10% probability per character.

#### Scenario: Character mutation
- **WHEN** the rain animation advances one tick
- **THEN** each visible trail character SHALL have a ~10% chance of being replaced with a different random character from the character set

### Requirement: Color gradient trail
The rain trail SHALL display a color gradient from head to tail, using one of four color tiers (green, amber, red, grey) determined by the sampled agent's health state. The default green gradient SHALL be:
- Head character: bright white (#FFFFFF)
- Next 2-3 characters: neon green (#39FF14)
- Middle trail: medium green (#00AA00)
- Tail characters: dark green (#005500)

Characters beyond the trail length SHALL not be rendered (transparent/black background).

Additional color gradients (amber, red, grey) are defined in the `ambient-rain` capability.

#### Scenario: Trail gradient is visible
- **WHEN** a rain column is active with its head at row N and green color tier
- **THEN** the character at row N SHALL be white, characters at N-1 to N-3 SHALL be bright green, and remaining trail characters SHALL fade from medium to dark green

#### Scenario: Non-green trail gradient
- **WHEN** a rain column has amber, red, or grey color tier
- **THEN** the column SHALL use the corresponding gradient as defined in the ambient-rain spec

### Requirement: Animation tick
The screensaver SHALL use a dedicated animation tick of approximately 80ms (~12.5 FPS). This tick SHALL only run while the screensaver view is active. The existing 1-second clock tick SHALL continue running independently so agent data remains current.

#### Scenario: Animation tick starts on screensaver activation
- **WHEN** the screensaver view becomes active
- **THEN** an 80ms animation tick SHALL start driving the rain animation

#### Scenario: Animation tick stops on screensaver deactivation
- **WHEN** the screensaver view is dismissed
- **THEN** the 80ms animation tick SHALL stop

### Requirement: Idle timeout activation
The screensaver SHALL activate automatically after 120 seconds of no keypresses. The idle counter SHALL increment on each 1-second clock tick and reset to zero on any keypress. The screensaver SHALL remember which view (dashboard or detail) was active before activation.

#### Scenario: Idle timeout triggers screensaver
- **WHEN** no keypress has occurred for 120 seconds
- **THEN** the TUI SHALL transition to the screensaver view

#### Scenario: Keypress resets idle counter
- **WHEN** the user presses any key while on the dashboard or detail view
- **THEN** the idle counter SHALL reset to zero

### Requirement: Manual toggle
The user SHALL be able to activate the screensaver by pressing `m` from the dashboard or detail view. The screensaver SHALL remember which view was active before activation.

#### Scenario: Manual activation from dashboard
- **WHEN** the user presses `m` on the dashboard
- **THEN** the TUI SHALL transition to the screensaver view

#### Scenario: Manual activation from detail
- **WHEN** the user presses `m` on the detail view
- **THEN** the TUI SHALL transition to the screensaver view

### Requirement: Dismiss on any keypress
Any keypress while the screensaver is active SHALL dismiss it and return to the previously active view (dashboard or detail). The idle counter SHALL reset to zero on dismissal.

#### Scenario: Dismiss returns to previous view
- **WHEN** the user presses any key while the screensaver is active
- **THEN** the TUI SHALL return to the view that was active before the screensaver

#### Scenario: Dismiss resets idle counter
- **WHEN** the screensaver is dismissed
- **THEN** the idle counter SHALL be reset to zero

### Requirement: Rain state initialization
The rain column state SHALL be freshly initialized each time the screensaver activates. Columns SHALL start with randomized head positions, speeds, and trail lengths so the animation begins mid-flow rather than with all columns at the top. Each column SHALL sample a random agent from the current fleet to determine its initial color tier.

#### Scenario: Fresh state on each activation
- **WHEN** the screensaver activates (via idle timeout or manual toggle)
- **THEN** the rain columns SHALL be initialized with random starting positions and fleet-aware color assignments to create an immediate mid-rain appearance

#### Scenario: Initialization with no agents
- **WHEN** the screensaver activates with no connected agents
- **THEN** all columns SHALL initialize with the default green color tier
