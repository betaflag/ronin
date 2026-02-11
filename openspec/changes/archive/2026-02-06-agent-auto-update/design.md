## Context

Communication is currently one-way: agent→server (heartbeats). The agent's `runSession` only writes. To push updates (or any future server→agent command), the agent needs to read from the WebSocket too. The agent now runs as a system service via `kardianos/service` with auto-restart on exit, which simplifies the update restart story.

## Goals / Non-Goals

**Goals:**
- Agent can receive and process messages from the server
- Server can push a new agent binary to a specific connected agent (push model)
- Agent can request the latest binary from the server via `ronin-agent update` (pull model)
- Agent applies update using `minio/selfupdate`, then exits — service manager restarts with new binary
- Agent version visible in TUI detail view

**Non-Goals:**
- Rollback mechanism — just push the old binary again
- Updating all agents at once — one at a time from detail view (batch can come later)
- Delta/patch updates — full binary transfer is fine for ~15MB

## Decisions

### 1. Agent read loop

**Decision**: Add a goroutine in `runSession` that reads from the WebSocket and sends received messages to a channel. The heartbeat sender select-loop reads from this channel alongside the ticker and context.

**Rationale**: Gorilla/websocket only allows one concurrent reader. A dedicated read goroutine feeding a channel is the standard pattern. When the read goroutine gets an error (connection closed), it closes the channel, which signals the heartbeat loop to exit.

### 2. Update delivery via binary WebSocket frame

**Decision**: The server sends the update as a single binary WebSocket frame. Before sending, it sends a JSON `update.start` envelope so the agent knows a binary frame is coming. The agent reads the next message as binary and applies it.

**Rationale**: Avoids base64 encoding (33% overhead) and keeps the binary transfer clean. The JSON signal message lets the agent prepare. Go's gorilla/websocket handles binary frames natively.

### 3. Self-replacement via `minio/selfupdate`

**Decision**: Use `minio/selfupdate` to apply the binary update. The library handles temp file creation, atomic rename, and permission preservation. After successful apply, the agent calls `os.Exit(0)`.

**Rationale**: Battle-tested library (used in MinIO itself). Handles edge cases we'd otherwise write by hand: atomic rename, permission copying, cross-platform compatibility. The service manager (`kardianos/service` with `KeepAlive: true`) detects the exit and restarts the agent — the new binary starts automatically.

**Alternative**: Hand-rolled temp+rename+spawn. More code, more edge cases, and the spawn step is unnecessary now that the service manager handles restart.

### 4. Pull-based update (`ronin-agent update`)

**Decision**: Add an `update` subcommand. It connects to the server via WebSocket, sends an `update.request` envelope containing its current version, and waits for either `update.start` + binary (newer version available) or `update.none` (already up to date). Uses the config file for the server URL.

**Rationale**: Complements the push model. Useful when agents are offline during a push, or for "hey team, update when you can" workflows. Reuses the same binary transfer mechanism.

### 5. Version injection

**Decision**: A `Version` variable in `cmd/ronin-agent/main.go` set via `-ldflags "-X main.Version=..."`. Passed to `agent.New()` and included in heartbeat payload. The `VERSION` in the Makefile is used as the source.

**Rationale**: Standard Go pattern. Zero runtime cost.

### 6. Server-side send and update request handling

**Decision**: Add a `Send(id string, data []byte, messageType int)` method to the Registry. For push: the server reads the binary file, sends `update.start` then binary frame. For pull: when the server receives `update.request` from an agent, it compares the agent's version to the configured binary version and responds accordingly.

**Rationale**: The connection is already stored in AgentInfo. The server needs a configured `--update-binary` path pointing to the latest agent binary.

## Risks / Trade-offs

- **[Risk] Large binary frame** (~15MB) → gorilla/websocket handles this fine; Cloudflare Tunnel free tier allows messages up to 100MB.
- **[Risk] Service manager doesn't restart** → `KeepAlive: true` in the service config handles this. If the agent wasn't installed as a service, `os.Exit(0)` just exits.
- **[Risk] Rename fails on some OS** → `minio/selfupdate` handles atomic rename cross-platform. On failure, agent logs the error and continues running.
