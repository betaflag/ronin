## Context

The heartbeat currently includes a local IP from `net.InterfaceAddrs()`. For a geographically distributed fleet, the operator needs to see where devices are — public IP and city. This requires the agent to call an external geo-IP API.

## Goals / Non-Goals

**Goals:**
- Agent resolves public IP + city + country via a free geo-IP API
- Cache the result to stay well under API rate limits
- Include geo data in the heartbeat payload
- Show location in the dashboard and detail view

**Non-Goals:**
- Lat/lon coordinates or map integration
- User-configurable geo API provider
- Offline geo-IP database (like MaxMind GeoLite2)
- Geo data for the server itself

## Decisions

### 1. Use ip-api.com as the geo-IP provider

Single HTTP GET to `http://ip-api.com/json/` returns `{ query, city, country, countryCode }` — everything we need in one call. Free tier allows 45 req/min which is plenty with caching.

**Alternative considered:** ipinfo.io — requires optional token for higher limits, HTTPS (slightly slower). ip-api.com is simpler and sufficient.

### 2. Cache geo result, refresh every 30 minutes

The agent calls the API once at startup, caches the result, and refreshes in the background every 30 minutes. Public IPs rarely change — 30-minute refresh catches DHCP renewals without hammering the API. For 50 agents this means ~100 API calls/hour total.

**Alternative considered:** Refresh only when public IP changes (check IP first, then geo). Adds complexity for minimal benefit. 30-minute unconditional refresh is simpler.

### 3. Geo lookup is best-effort — failures don't break heartbeats

If the API is unreachable (firewall, rate limit, DNS failure), the agent sends empty strings for `public_ip`, `city`, `country`. The heartbeat still goes out with all other metrics. The dashboard shows "—" for location instead of blocking.

### 4. Dashboard replaces IP column with LOCATION

The `IP` column becomes `LOCATION`, showing `City, CC` (e.g., "Montreal, CA"). The local IP moves to the detail view only — it's still useful for LAN troubleshooting but doesn't need prime dashboard real estate.

## Risks / Trade-offs

- **External API dependency** → If ip-api.com goes down or changes their API, geo stops working. Mitigation: best-effort design means everything else keeps working. Can swap provider later.
- **Privacy** → Agent's public IP is sent to a third-party service. Acceptable for a corporate fleet. If a user objects, they can firewall the API and geo will gracefully degrade.
- **HTTP not HTTPS for ip-api.com free tier** → ip-api.com free tier only supports HTTP. The response (public IP + city) is not sensitive since the API already knows the IP from the request. Acceptable.
