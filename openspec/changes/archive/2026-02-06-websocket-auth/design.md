## Context

The WebSocket endpoint at `/ws` accepts all connections unconditionally. `CheckOrigin` returns `true`, and the first heartbeat registers the sender in the agent registry. The server is exposed via Cloudflare Tunnel on a public URL. There is no authentication, no authorization, and no mechanism to reject rogue clients.

The system has two binaries (`ronin`, `ronin-agent`), no database, and no user management. The fleet is ~50 devices managed by a single operator.

## Goals / Non-Goals

**Goals:**
- Prevent unauthorized clients from connecting to the WebSocket endpoint
- Require minimal configuration (one flag/field on each side)
- Work transparently through Cloudflare Tunnel
- Remain optional for local development (no token = open access with a warning)

**Non-Goals:**
- Per-agent identity or revocation (all agents share the same token)
- Token rotation protocol (manual rotate-and-redeploy is acceptable for 50 devices)
- Encrypting the WebSocket payload (Cloudflare Tunnel already provides TLS)
- Rate limiting or brute-force protection on the auth check

## Decisions

### 1. Auth mechanism: Bearer token in HTTP header

The agent sends the token as an `Authorization: Bearer <token>` HTTP header during the WebSocket upgrade handshake. The server reads the header before calling `upgrader.Upgrade`.

**Why not URL query parameter?** Tokens in URLs leak into access logs, Cloudflare analytics, and browser history. HTTP headers are standard and kept out of logs by default.

**Why not first-message auth?** Checking before upgrade means rejected clients never become WebSocket connections. No resources are allocated, no goroutines are spawned, and the server returns a clean HTTP 401.

### 2. Auth is optional (no token = open)

When the server's `--token` flag is empty, auth is disabled. The server logs `WARNING: No --token set. Server is accepting unauthenticated connections.` at startup. This keeps local development frictionless.

When the agent's config has no `token` field (or it's empty), it dials without the `Authorization` header. This preserves backward compatibility with existing `config.json` files.

### 3. Token passed via CLI flags and stored in config

Server: `ronin --token SECRET` — stored in `Server.Token`.

Agent: `ronin-agent install --server wss://... --token SECRET` — stored in `config.json` as `"token": "SECRET"`. The running agent reads it from config on startup, same as the server URL.

The `update` subcommand already calls `LoadConfig()`, so it gets the token automatically.

### 4. Constant-time comparison

Token comparison uses `crypto/subtle.ConstantTimeCompare` to avoid timing side-channels. This is standard practice even for pre-shared keys.

### 5. Agent dial uses custom HTTP header

gorilla/websocket's `Dial` accepts an `http.Header` parameter. The agent passes `http.Header{"Authorization": {"Bearer " + token}}` when the token is non-empty. No changes to the WebSocket protocol itself.

## Risks / Trade-offs

**Single shared secret across all agents** → If one endpoint is compromised, the attacker has the token for the entire fleet. Acceptable for a 50-device fleet with a single operator. Mitigation: rotate the token and redeploy.

**Token stored in plaintext in config.json** → An attacker with filesystem access to an endpoint can read the token. Mitigation: config file permissions are already 0644; should tighten to 0600. The token is no more sensitive than the server URL itself (which is also in the config).

**No graceful token rotation** → Changing the token requires updating every agent's config and restarting. For 50 devices this is manageable via the existing update-push mechanism or a simple script. A rotation protocol is a non-goal.

**Cloudflare Tunnel terminates TLS** → Cloudflare can see the `Authorization` header in transit. This is inherent to using their tunnel. The token protects against random internet scanners, not against Cloudflare themselves.
