## Context

Ronin operators currently have no way to access an interactive shell on managed endpoints through the TUI. Troubleshooting requires separate SSH/RDP setups, which defeats the purpose of a unified RMM tool. Agents already maintain persistent outbound WebSocket connections to the server, making it natural to tunnel shell access over this existing infrastructure.

## Goals / Non-Goals

**Goals:**
- Enable interactive shell access to any online agent from the TUI
- Tunnel SSH over the existing WebSocket infrastructure (no new inbound ports on agents)
- Cross-platform: zsh on macOS, PowerShell on Windows, bash on Linux
- Fit the hacker aesthetic — "hacking" animation when opening a shell
- Clean teardown when SSH disconnects or agent goes offline

**Non-Goals:**
- Building a terminal emulator inside the TUI (use the user's real terminal via SSH)
- Multi-session support (one tunnel per agent at a time is sufficient)
- Persistent shell sessions or session recording
- Custom authentication (tunnel is already auth'd by the WebSocket token)

## Decisions

### 1. Separate WebSocket for tunnel data (not multiplexed)

**Decision:** Agent dials a second outbound WebSocket (`/ws/tunnel?id=<tunnel_id>`) dedicated to binary tunnel data.

**Rationale:** The heartbeat connection carries JSON text frames with protocol envelopes. Mixing binary SSH data onto the same connection would require framing/multiplexing logic, complicate the read loop, and risk blocking heartbeats during large data transfers. A dedicated connection keeps concerns separated and is simpler to implement and debug.

**Alternatives considered:**
- Multiplex on primary WS with message framing — more complex, risk of head-of-line blocking on heartbeats
- Use a completely separate TCP connection — would require inbound port on agent, breaking the firewall-friendly model

### 2. SSH over WebSocket (not raw PTY relay)

**Decision:** Agent runs an embedded SSH server (gliderlabs/ssh) on a local address, and the server bridges a local TCP port to the tunnel WebSocket. The user connects via standard `ssh` command.

**Rationale:** SSH provides a proper terminal protocol with window resizing, signal handling, and encryption. Using the user's real terminal gives a full-featured experience (scrollback, copy/paste, tab completion). The `gliderlabs/ssh` library provides a minimal embedded SSH server that's easy to integrate.

**Alternatives considered:**
- Raw PTY relay over WebSocket — no window resize support, no proper terminal negotiation
- Embed a terminal in the TUI using bubbletea — extremely complex, poor UX compared to a real terminal

### 3. go-pty for cross-platform PTY

**Decision:** Use `github.com/aymanbagabas/go-pty` for PTY allocation.

**Rationale:** Provides a unified API across Unix PTY and Windows ConPTY. Handles window resizing. Well-maintained and used by Charm ecosystem.

**Alternatives considered:**
- `creack/pty` — Unix only, no Windows ConPTY support
- `os/exec` without PTY — no interactive terminal support

### 4. Ephemeral host key, accept any password

**Decision:** Generate a new SSH host key per tunnel session. Accept any password for SSH auth.

**Rationale:** The tunnel WebSocket is already authenticated via the server's Bearer token. Adding SSH auth would be redundant friction. The SSH command includes `-o StrictHostKeyChecking=no` to handle the ephemeral key. This is safe because traffic only flows over `localhost` and the authenticated WebSocket.

### 5. TCP-WS bridge on server side

**Decision:** Server opens a TCP listener on `127.0.0.1:0` (random port), then bridges accepted connections to the agent's tunnel WebSocket using bidirectional binary frame relay.

**Rationale:** Standard SSH clients connect over TCP. By bridging TCP ↔ WS, the user can use any SSH client. Binding to `127.0.0.1` ensures the port is not externally accessible. Using port 0 avoids conflicts.

### 6. Agent write mutex for concurrent WS writes

**Decision:** Add a `sync.Mutex` to the Agent struct to serialize writes to the primary WebSocket connection.

**Rationale:** With shell tunnels, the agent may need to send `shell.ready` on the primary connection while the heartbeat ticker is also writing. gorilla/websocket does not support concurrent writes, so a mutex is required.

## Risks / Trade-offs

- **[Ephemeral host key warning]** → SSH command includes `-o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null` to suppress. Users must paste the full command.
- **[One tunnel per agent]** → Sufficient for a ~50 device fleet. Could be extended later if needed.
- **[Agent must have shell access]** → The agent runs as a service (often as root/SYSTEM), so the shell will have elevated privileges. This is intentional for an RMM tool.
- **[New dependencies]** → `gliderlabs/ssh` and `go-pty` increase binary size slightly. Both are well-maintained Go libraries.
- **[Windows ConPTY]** → Requires Windows 10 1809+. All supported fleet devices meet this.
