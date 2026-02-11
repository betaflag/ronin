## ADDED Requirements

### Requirement: Alias store persistence
The server SHALL maintain an alias store that maps agent IDs to user-assigned display names. The store SHALL be persisted as a JSON file at `~/.ronin/aliases.json`. The `~/.ronin/` directory SHALL be created automatically if it does not exist.

#### Scenario: Load aliases on startup
- **WHEN** the server starts
- **THEN** it SHALL load aliases from `~/.ronin/aliases.json` if the file exists

#### Scenario: Missing alias file
- **WHEN** `~/.ronin/aliases.json` does not exist on startup
- **THEN** the alias store SHALL start empty (no error)

#### Scenario: Corrupted alias file
- **WHEN** `~/.ronin/aliases.json` contains invalid JSON
- **THEN** the alias store SHALL log a warning and start empty

### Requirement: Alias CRUD operations
The alias store SHALL support Get(id), Set(id, name), and Delete(id) operations. Set and Delete SHALL trigger an immediate save to disk. Operations SHALL be safe for concurrent access.

#### Scenario: Set alias
- **WHEN** the user assigns alias "Nicolas MacBook" to agent "Mac-8f2a"
- **THEN** the alias store SHALL persist the mapping and the file SHALL contain the updated entry

#### Scenario: Get alias
- **WHEN** the alias for agent "Mac-8f2a" is requested and an alias exists
- **THEN** the store SHALL return "Nicolas MacBook"

#### Scenario: Get missing alias
- **WHEN** the alias for an agent is requested and no alias exists
- **THEN** the store SHALL return an empty string

#### Scenario: Delete alias
- **WHEN** an alias is deleted for an agent
- **THEN** the entry SHALL be removed from the store and the file

### Requirement: Alias integration with registry
The AgentInfo struct SHALL include an `Alias` field. When an agent registers or updates, the registry SHALL populate the Alias field from the alias store. When an alias is set or deleted, the registry SHALL update the corresponding AgentInfo's Alias field.

#### Scenario: Agent connects with existing alias
- **WHEN** an agent with ID "Mac-8f2a" connects and has alias "Nicolas MacBook" in the store
- **THEN** its AgentInfo.Alias SHALL be "Nicolas MacBook"

#### Scenario: Alias set for connected agent
- **WHEN** the user renames a connected agent
- **THEN** the AgentInfo.Alias SHALL be updated immediately

### Requirement: Display name resolution
A display name helper SHALL return the alias if set, otherwise the hostname. This SHALL be used wherever the agent name is displayed in the dashboard HOST column and detail view panel title.

#### Scenario: Agent with alias
- **WHEN** an agent has alias "Nicolas MacBook"
- **THEN** the display name SHALL be "Nicolas MacBook"

#### Scenario: Agent without alias
- **WHEN** an agent has no alias
- **THEN** the display name SHALL be the agent's hostname
