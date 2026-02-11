## ADDED Requirements

### Requirement: Fleet health color mapping
Each rain column SHALL be assigned a color tier based on a randomly sampled agent's health state when the column spawns or respawns. The color tiers SHALL be:
- **Green**: Agent is online, CPU < 70%, and no compliance issues (firewall on, disk encrypted, 0 pending updates)
- **Amber**: Agent is online, CPU >= 70% and < 90%, OR has compliance issues
- **Red**: Agent is online and CPU >= 90%
- **Grey**: Agent is offline

#### Scenario: Healthy agent produces green column
- **WHEN** a column spawns and samples an agent with status "online", CPU 45%, firewall on, disk encrypted, 0 pending updates
- **THEN** the column SHALL use the green trail gradient

#### Scenario: High CPU produces amber column
- **WHEN** a column spawns and samples an agent with status "online" and CPU 75%
- **THEN** the column SHALL use the amber trail gradient

#### Scenario: Critical CPU produces red column
- **WHEN** a column spawns and samples an agent with status "online" and CPU 92%
- **THEN** the column SHALL use the red trail gradient

#### Scenario: Compliance issue produces amber column
- **WHEN** a column spawns and samples an agent with status "online", CPU 30%, but firewall off
- **THEN** the column SHALL use the amber trail gradient

#### Scenario: Offline agent produces grey column
- **WHEN** a column spawns and samples an agent with status "offline"
- **THEN** the column SHALL use the grey trail gradient

### Requirement: Statistical color distribution
The screensaver SHALL NOT map agents to specific screen columns. Instead, each column SHALL randomly sample from the full agent list when determining its color. Over many columns, the proportion of green/amber/red/grey columns SHALL statistically approximate the proportion of healthy/warning/critical/offline agents.

#### Scenario: Color distribution reflects fleet state
- **WHEN** 45 of 50 agents are healthy, 3 have CPU > 70%, and 2 are offline
- **THEN** approximately 90% of columns SHALL be green, 6% amber, and 4% grey

### Requirement: No-agent fallback
When no agents are connected, all columns SHALL use the default green color tier, matching the original screensaver behavior.

#### Scenario: Empty fleet shows green rain
- **WHEN** the screensaver activates with zero connected agents
- **THEN** all columns SHALL render with the green trail gradient

### Requirement: Agent name surfacing
The screensaver SHALL periodically inject agent names as falling text within the rain. Names SHALL cycle through all agents in sequence. A new name SHALL be injected approximately every 3 seconds (approximately every 37 animation ticks at 80ms). Each name SHALL fall vertically in a single column, one character per row, using the same trail fade physics as normal rain characters.

#### Scenario: Name appears in rain
- **WHEN** 3 seconds have elapsed since the last name injection
- **THEN** the next agent's display name (alias if set, otherwise hostname) SHALL begin falling from the top of a randomly selected column

#### Scenario: Names cycle through fleet
- **WHEN** all agents have had their names displayed
- **THEN** the cycle SHALL restart from the first agent

### Requirement: Name fall speed
Agent names SHALL always fall at speed 1 (1 row per animation tick), regardless of the column's normal speed setting, to ensure readability.

#### Scenario: Name falls at consistent speed
- **WHEN** a name is falling in a column that normally has speed 3
- **THEN** the name characters SHALL advance at 1 row per tick until the name has fully passed

### Requirement: Name color
The head character of a falling name SHALL use the color tier of the sampled agent (green for healthy, amber for warning, red for critical, grey for offline). The trailing characters SHALL fade using the same agent's color gradient.

#### Scenario: Online agent name is green
- **WHEN** a healthy online agent's name is falling
- **THEN** the head character SHALL be bright white/green and trailing characters SHALL fade through the green gradient

#### Scenario: Offline agent name is grey
- **WHEN** an offline agent's name is falling
- **THEN** the head character SHALL be grey and trailing characters SHALL fade through the grey gradient

### Requirement: Trail color gradients
The screensaver SHALL support four color gradients, each with four tiers (head, bright, mid, dim):
- **Green** (default): white head → neon green → medium green → dark green
- **Amber**: white head → amber (#FFAA00) → dark amber (#AA7700) → dim amber (#554400)
- **Red**: white head → bright red (#FF3333) → medium red (#AA2222) → dim red (#551111)
- **Grey**: light grey head (#888888) → medium grey (#666666) → dark grey (#444444) → dim grey (#222222)

#### Scenario: Amber gradient renders correctly
- **WHEN** an amber-tier column is active
- **THEN** its head character SHALL be white, next 2-3 characters amber, middle trail dark amber, and tail dim amber

### Requirement: Column resumes after name
After a name has fully passed through a column (all characters have scrolled off or faded), the column SHALL resume normal katakana rain behavior with its original speed and a freshly sampled color tier.

#### Scenario: Column resumes normal rain after name
- **WHEN** the last character of a falling name has faded beyond the trail length
- **THEN** the column SHALL resume falling random katakana characters at its normal speed
