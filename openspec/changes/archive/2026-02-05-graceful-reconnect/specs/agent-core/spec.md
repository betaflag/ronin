## MODIFIED Requirements

### Requirement: Agent ID generation
The agent SHALL obtain its ID by calling a persistent ID loader that reads from `$HOME/.ronin-agent-id` (creating the file on first run). The ID format SHALL remain `<hostname>-<4 random hex chars>`. If the file cannot be read or written, the agent SHALL fall back to generating a random ID for the session.

#### Scenario: Agent ID format
- **WHEN** the agent starts
- **THEN** its ID SHALL match the pattern `<hostname>-[0-9a-f]{4}`

#### Scenario: Agent restarted
- **WHEN** the agent process restarts on the same machine
- **THEN** it SHALL use the same ID as the previous run (read from the ID file)
