## ADDED Requirements

### Requirement: Geo-IP lookup
The agent SHALL resolve its public IP address, city, and country code by calling the ip-api.com JSON API (`http://ip-api.com/json/`). The lookup SHALL be performed once at startup and the result cached.

#### Scenario: Successful lookup
- **WHEN** the agent starts and the geo-IP API is reachable
- **THEN** the agent SHALL store the public IP, city, and country code from the response

#### Scenario: API unreachable
- **WHEN** the geo-IP API is unreachable or returns an error
- **THEN** the agent SHALL use empty strings for public_ip, city, and country (not crash or skip heartbeats)

### Requirement: Cached geo refresh
The agent SHALL refresh the geo-IP cache in the background every 30 minutes. The refresh SHALL be non-blocking — heartbeats continue using the cached values during a refresh.

#### Scenario: Background refresh
- **WHEN** 30 minutes have elapsed since the last geo lookup
- **THEN** the agent SHALL re-call the geo-IP API and update the cached values

#### Scenario: Refresh failure
- **WHEN** the background refresh fails
- **THEN** the agent SHALL keep the previously cached values (not clear them)

### Requirement: Geo data in heartbeat
The agent SHALL include `public_ip`, `city`, and `country` from the geo cache in every heartbeat payload.

#### Scenario: Heartbeat includes geo fields
- **WHEN** the agent sends a heartbeat
- **THEN** the payload SHALL include `public_ip`, `city`, and `country` fields with the cached values
