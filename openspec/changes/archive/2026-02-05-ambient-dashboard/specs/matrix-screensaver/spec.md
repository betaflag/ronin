## MODIFIED Requirements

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

### Requirement: Rain state initialization
The rain column state SHALL be freshly initialized each time the screensaver activates. Columns SHALL start with randomized head positions, speeds, and trail lengths so the animation begins mid-flow rather than with all columns at the top. Each column SHALL sample a random agent from the current fleet to determine its initial color tier.

#### Scenario: Fresh state on each activation
- **WHEN** the screensaver activates (via idle timeout or manual toggle)
- **THEN** the rain columns SHALL be initialized with random starting positions and fleet-aware color assignments to create an immediate mid-rain appearance

#### Scenario: Initialization with no agents
- **WHEN** the screensaver activates with no connected agents
- **THEN** all columns SHALL initialize with the default green color tier
