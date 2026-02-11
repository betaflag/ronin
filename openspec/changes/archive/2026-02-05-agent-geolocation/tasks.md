## 1. Protocol

- [x] 1.1 Add `PublicIP`, `City`, `Country` fields to `HeartbeatPayload` in `internal/protocol/message.go`

## 2. Agent Geo Lookup

- [x] 2.1 Create `internal/agent/geo.go` — `GeoInfo` struct (PublicIP, City, Country), `LookupGeo()` function that calls `http://ip-api.com/json/` and parses the response
- [x] 2.2 Add geo cache to agent: call `LookupGeo()` at startup, store result, start background goroutine that refreshes every 30 minutes
- [x] 2.3 Include cached geo fields in `CollectSysInfo()` return value — pass geo cache to sysinfo or merge in the heartbeat sender

## 3. Server Registry

- [x] 3.1 Add `PublicIP`, `City`, `Country` fields to `AgentInfo` in `internal/server/registry.go`
- [x] 3.2 Update `Registry.Update()` to accept and store the new geo fields from heartbeat
- [x] 3.3 Update `handleHeartbeat()` in `internal/server/server.go` to pass geo fields to `Registry.Update()`

## 4. TUI

- [x] 4.1 Update dashboard table in `internal/tui/dashboard.go` — replace `IP` column with `LOCATION` column showing `City, CC` (or `—` if empty)
- [x] 4.2 Update detail view header in `internal/tui/detail.go` — show local IP, public IP, and location (city, country)

## 5. Verify

- [x] 5.1 Build and test: start `ronin`, connect agent, verify LOCATION column shows city in dashboard, detail view shows both IPs and location
