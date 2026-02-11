## Why

The dashboard currently shows the agent's local/private IP (e.g., `192.168.1.10`), which tells the operator nothing about where the device physically is. For a distributed fleet across offices or remote workers, seeing the public IP and city (e.g., "Montreal, CA") makes it immediately obvious which site or region a device belongs to.

## What Changes

- Add `public_ip`, `city`, and `country` fields to the heartbeat payload
- Agent calls a free geo-IP API (ip-api.com) once at startup and caches the result, refreshing every 30 minutes to stay under rate limits
- Dashboard replaces the `IP` column with a `LOCATION` column showing `City, CC` (e.g., "Montreal, CA")
- Detail view shows both local IP and public IP + city

## Capabilities

### New Capabilities
- `agent-geo`: Agent-side geo-IP lookup with caching — resolves public IP, city, and country via external API

### Modified Capabilities
- `protocol`: Adding `public_ip`, `city`, `country` fields to the heartbeat payload
- `server`: Adding `PublicIP`, `City`, `Country` fields to `AgentInfo` in the registry
- `tui-dashboard`: Replacing `IP` column with `LOCATION` column showing city and country
- `agent-detail-view`: Adding public IP and location to the detail view header

## Impact

- **Modified code**: `internal/protocol/message.go` (payload fields), `internal/server/registry.go` (AgentInfo fields + Update), `internal/agent/sysinfo.go` (geo lookup), `internal/tui/dashboard.go` (column change), `internal/tui/detail.go` (header change)
- **New code**: `internal/agent/geo.go` (geo-IP client with caching)
- **External dependency**: HTTP call to `ip-api.com/json/` (free, no auth, no new Go dependencies — uses `net/http` + `encoding/json`)
- **No breaking changes**: New heartbeat fields are additive; older agents without them just show empty location
