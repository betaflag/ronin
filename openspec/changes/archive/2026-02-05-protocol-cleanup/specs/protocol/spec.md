## ADDED Requirements

### Requirement: Backward compatible wire format
The heartbeat JSON payload SHALL use a flat key-value structure. New fields MAY be added to the payload without breaking older agents or servers. `json.Unmarshal` SHALL ignore unknown fields and zero-fill missing fields.

#### Scenario: New agent sends to old server
- **WHEN** a newer agent sends a heartbeat containing fields the server does not know about
- **THEN** the server SHALL ignore the unknown fields and process all known fields normally

#### Scenario: Old agent sends to new server
- **WHEN** an older agent sends a heartbeat missing fields the server expects
- **THEN** the server SHALL treat missing fields as zero values (empty string, 0) and process the heartbeat normally
