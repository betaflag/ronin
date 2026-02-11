## MODIFIED Requirements

### Requirement: Fleet dashboard table
The dashboard SHALL display a table of all registered agents with columns:
- HOST (hostname)
- OS
- LOCATION (city and country code, e.g., "Montreal, CA")
- CPU %
- MEM %
- DISK %
- STATUS (● online, ○ offline)

The table SHALL sort agents with online agents first, then alphabetically by hostname.

#### Scenario: Agents appear in table
- **WHEN** agents are connected and sending heartbeats
- **THEN** each agent SHALL appear as a row in the fleet table with current metrics and location

#### Scenario: No agents connected
- **WHEN** no agents are registered
- **THEN** the dashboard SHALL display an empty table with a message indicating no agents are connected

#### Scenario: Agent goes offline
- **WHEN** an agent's status changes to offline
- **THEN** its row SHALL show `○` status and metric values SHALL display as `—` (dash); location SHALL show last known value

#### Scenario: Agent with no geo data
- **WHEN** an agent has empty city and country fields
- **THEN** the LOCATION column SHALL display `—`
