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
- CMP (combined compliance indicator)

The table SHALL sort agents with online agents first, then alphabetically by display name.

#### Scenario: Agents appear in table
- **WHEN** agents are connected and sending heartbeats
- **THEN** each agent SHALL appear as a row in the fleet table with its display name, mini bar metrics, and compliance indicator

#### Scenario: No agents connected
- **WHEN** no agents are registered
- **THEN** the dashboard SHALL display an empty table with a message indicating no agents are connected

#### Scenario: Agent goes offline
- **WHEN** an agent's status changes to offline
- **THEN** its row SHALL show `○` status, metric bars SHALL display as `—` (dash), and CMP SHALL show `—`

#### Scenario: Agent with no geo data
- **WHEN** an agent has empty city and country fields
- **THEN** the LOCATION column SHALL display `—`
