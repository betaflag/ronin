## ADDED Requirements

### Requirement: Embedded SSH server on agent
The agent SHALL embed an SSH server using `gliderlabs/ssh` that listens on a local address. The SSH server SHALL generate an ephemeral ED25519 host key per session. The SSH server SHALL accept any password (authentication is handled at the WebSocket tunnel layer). The SSH session handler SHALL spawn a PTY-backed shell process using `go-pty`.

#### Scenario: SSH server starts for tunnel
- **WHEN** the agent receives a `shell.open` message
- **THEN** it SHALL start an embedded SSH server on `127.0.0.1:0` with an ephemeral host key

#### Scenario: SSH client connects
- **WHEN** an SSH client connects to the embedded server
- **THEN** the server SHALL accept the connection regardless of the password provided

#### Scenario: SSH session starts
- **WHEN** an SSH session requests a shell (pty-req + shell)
- **THEN** the agent SHALL spawn a PTY with the platform default shell and bidirectionally copy data between the PTY and the SSH channel

### Requirement: Platform default shell
The agent SHALL select the default shell based on the operating system:
- macOS (`darwin`): `/bin/zsh`
- Windows: `powershell.exe`
- Linux: `/bin/bash`

#### Scenario: Shell on macOS
- **WHEN** a shell session starts on a macOS agent
- **THEN** the PTY SHALL spawn `/bin/zsh`

#### Scenario: Shell on Windows
- **WHEN** a shell session starts on a Windows agent
- **THEN** the PTY SHALL spawn `powershell.exe`

#### Scenario: Shell on Linux
- **WHEN** a shell session starts on a Linux agent
- **THEN** the PTY SHALL spawn `/bin/bash`

### Requirement: Tunnel WebSocket connection
When the agent receives a `shell.open` message on its primary WebSocket, it SHALL dial a second outbound WebSocket to the server at `/ws/tunnel?id=<tunnel_id>`. The tunnel WebSocket SHALL carry binary frames bidirectionally between the SSH server and the server-side TCP bridge. The agent SHALL include the same `Authorization: Bearer <token>` header as the primary connection.

#### Scenario: Agent dials tunnel WebSocket
- **WHEN** the agent processes a `shell.open` message with a `tunnel_id`
- **THEN** it SHALL dial `<server_base_url>/ws/tunnel?id=<tunnel_id>` with the auth token

#### Scenario: Tunnel URL derivation
- **WHEN** the primary connection URL is `wss://example.com/ws`
- **THEN** the tunnel URL SHALL be `wss://example.com/ws/tunnel?id=<tunnel_id>`

#### Scenario: Tunnel data relay
- **WHEN** the tunnel WebSocket is connected
- **THEN** binary frames from the server SHALL be forwarded to the SSH server, and data from the SSH server SHALL be sent as binary frames to the server

### Requirement: Shell ready notification
After the agent successfully starts the SSH server and connects the tunnel WebSocket, it SHALL send a `shell.ready` message on the primary WebSocket with the `tunnel_id` in the payload.

#### Scenario: Shell ready sent
- **WHEN** the embedded SSH server is listening and the tunnel WebSocket is connected
- **THEN** the agent SHALL send a `shell.ready` envelope on the primary connection

### Requirement: Tunnel cleanup
The tunnel SHALL be torn down when any of the following occurs: the SSH client disconnects, the tunnel WebSocket closes, or a `shell.close` message is received. Cleanup SHALL close the SSH server, the tunnel WebSocket, and release all associated resources.

#### Scenario: SSH client disconnects
- **WHEN** the SSH client closes its connection
- **THEN** the agent SHALL close the tunnel WebSocket and stop the SSH server

#### Scenario: Tunnel WebSocket closes
- **WHEN** the tunnel WebSocket connection is lost
- **THEN** the agent SHALL stop the SSH server and release resources

#### Scenario: Shell close message received
- **WHEN** the agent receives a `shell.close` message on the primary connection
- **THEN** the agent SHALL close the tunnel WebSocket and stop the SSH server

### Requirement: Server tunnel manager
The server SHALL maintain a `TunnelManager` that tracks active tunnels. Each tunnel SHALL have: a unique ID, the associated agent ID, a local TCP listener on `127.0.0.1:0`, a reference to the agent's tunnel WebSocket, a ready channel, and a done channel. The manager SHALL enforce one tunnel per agent at a time.

#### Scenario: Open tunnel for agent
- **WHEN** `Open(agentID)` is called and no tunnel exists for that agent
- **THEN** the manager SHALL create a tunnel with a TCP listener on a random port and return the tunnel

#### Scenario: Tunnel already exists for agent
- **WHEN** `Open(agentID)` is called and a tunnel already exists for that agent
- **THEN** the manager SHALL return the existing tunnel

#### Scenario: Close tunnel
- **WHEN** `Close(tunnelID)` is called
- **THEN** the manager SHALL close the TCP listener, close the tunnel WebSocket, signal the done channel, and remove the tunnel from both maps

### Requirement: Server TCP-WS bridge
When a TCP connection is accepted on the tunnel's listener, the server SHALL wait for the agent's tunnel WebSocket to connect (via the ready channel), then bidirectionally copy data between the TCP connection and the WebSocket using binary frames. The bridge SHALL handle cleanup when either side closes.

#### Scenario: TCP client connects before agent tunnel WS
- **WHEN** an SSH client connects to the tunnel TCP port before the agent's tunnel WebSocket is ready
- **THEN** the bridge SHALL wait on the ready channel until the agent connects, then begin data relay

#### Scenario: Bidirectional data flow
- **WHEN** both TCP and tunnel WebSocket are connected
- **THEN** data written to the TCP connection SHALL be sent as binary WS frames, and binary WS frames SHALL be written to the TCP connection

#### Scenario: One side closes
- **WHEN** either the TCP connection or the tunnel WebSocket closes
- **THEN** the bridge SHALL close the other side and clean up the tunnel

### Requirement: Server tunnel WebSocket endpoint
The server SHALL expose a WebSocket endpoint at `/ws/tunnel` that accepts a query parameter `id` (tunnel ID). The endpoint SHALL validate the auth token (same as `/ws`). On connection, it SHALL register the WebSocket with the tunnel manager and block until the tunnel is done.

#### Scenario: Agent connects to tunnel endpoint
- **WHEN** an agent dials `/ws/tunnel?id=<tunnel_id>` with a valid token
- **THEN** the server SHALL register the WebSocket with the corresponding tunnel and signal the ready channel

#### Scenario: Invalid tunnel ID
- **WHEN** an agent dials `/ws/tunnel?id=<unknown_id>`
- **THEN** the server SHALL close the WebSocket connection

#### Scenario: Missing auth token
- **WHEN** a request to `/ws/tunnel` lacks a valid auth token
- **THEN** the server SHALL respond with HTTP 401

### Requirement: Server OpenShell method
The server SHALL provide an `OpenShell(agentID) (int, error)` method that: checks for an existing tunnel (returns its port if found), creates a new tunnel via the manager, sends a `shell.open` message to the agent on its primary WebSocket, and returns the TCP port number.

#### Scenario: Open shell for online agent
- **WHEN** `OpenShell` is called for an online agent with no existing tunnel
- **THEN** it SHALL create a tunnel, send `shell.open` to the agent, and return the TCP port

#### Scenario: Open shell for agent with existing tunnel
- **WHEN** `OpenShell` is called for an agent that already has an active tunnel
- **THEN** it SHALL return the existing tunnel's port

#### Scenario: Open shell for offline agent
- **WHEN** `OpenShell` is called for an offline or unknown agent
- **THEN** it SHALL return an error

### Requirement: Tunnel cleanup on agent disconnect
When an agent's primary WebSocket disconnects, the server SHALL close any active tunnel for that agent.

#### Scenario: Agent goes offline with active tunnel
- **WHEN** an agent disconnects from the primary WebSocket while a tunnel is active
- **THEN** the server SHALL close and remove the tunnel

### Requirement: TUI hacking animation
When the user presses `s` in the detail view, the TUI SHALL display a multi-phase "hacking" animation (~3 seconds at 100ms ticks). The animation SHALL show lines appearing one at a time with a typing effect:
1. "ESTABLISHING SECURE TUNNEL" with progress dots
2. "NEGOTIATING ENCRYPTION" with random hex bytes
3. "AUTHENTICATING BEARER TOKEN" with progress dots
4. "OPENING BIDIRECTIONAL CHANNEL" with progress dots
5. "SPAWNING REMOTE SHELL" with progress dots
6. "ACCESS GRANTED" banner
7. The SSH command to connect

The animation SHALL use the existing TUI green/hacker aesthetic. The view SHALL respond to `Esc` to return to the detail view.

#### Scenario: User presses s in detail view
- **WHEN** the user presses `s` while viewing an online agent's details
- **THEN** the TUI SHALL switch to the hacking animation view and begin the tunnel setup concurrently

#### Scenario: Animation completes with successful tunnel
- **WHEN** the animation phases complete and the tunnel is ready
- **THEN** the TUI SHALL display the SSH command: `ssh -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null localhost -p <port>`

#### Scenario: User presses Esc during or after animation
- **WHEN** the user presses `Esc` in the hacking view
- **THEN** the TUI SHALL return to the detail view

### Requirement: Window resize support
The SSH session handler SHALL handle window resize requests from the SSH client and resize the PTY accordingly.

#### Scenario: Terminal window resized
- **WHEN** the SSH client sends a window-change request
- **THEN** the agent SHALL resize the PTY to match the new dimensions
