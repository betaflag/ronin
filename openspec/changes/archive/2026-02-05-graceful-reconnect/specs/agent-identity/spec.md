## ADDED Requirements

### Requirement: Persistent agent ID
The agent SHALL persist its ID to a file at `$HOME/.ronin-agent-id` on first run. On subsequent runs, the agent SHALL read the ID from this file instead of generating a new one.

#### Scenario: First run — no ID file exists
- **WHEN** the agent starts and `$HOME/.ronin-agent-id` does not exist
- **THEN** the agent SHALL generate a new ID in the format `<hostname>-<4hex>`, write it to `$HOME/.ronin-agent-id`, and use it for the session

#### Scenario: Subsequent run — ID file exists
- **WHEN** the agent starts and `$HOME/.ronin-agent-id` contains a valid ID
- **THEN** the agent SHALL read and use that ID (not generate a new one)

#### Scenario: ID file unreadable or HOME unset
- **WHEN** the agent cannot read or write the ID file (permissions, missing HOME, etc.)
- **THEN** the agent SHALL fall back to generating a random ID for the session (not crash)

### Requirement: ID file format
The ID file SHALL contain a single line with the agent ID string and no trailing newline or whitespace beyond the ID itself.

#### Scenario: File contents
- **WHEN** the agent writes the ID file
- **THEN** the file SHALL contain exactly the agent ID string (e.g., `MacBook-Pro-a1b2`)
