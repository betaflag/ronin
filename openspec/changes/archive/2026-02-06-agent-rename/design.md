## Context

The server currently has zero persistence — all agent data lives in an in-memory registry and is lost on restart. Agents identify themselves with a stable ID (persisted client-side in `~/.ronin-agent-id`) and send their OS hostname in each heartbeat. The dashboard displays the raw hostname which is often unhelpful (e.g., "Mac.localdomain", "DESKTOP-A1B2C3").

The rename feature introduces the first server-side persistence: a JSON alias file that maps agent IDs to user-chosen display names.

## Goals / Non-Goals

**Goals:**
- Let users assign friendly names to agents from the TUI
- Persist aliases across server restarts
- Display alias instead of hostname where it makes sense
- Keep the raw hostname accessible in the detail view

**Non-Goals:**
- Agent-side rename (no new protocol messages)
- Alias sync across multiple Ronin instances
- Alias history or undo
- Rename from outside the TUI (CLI flag, API, etc.)

## Decisions

### 1. Server-side alias store in `~/.ronin/aliases.json`

A simple JSON file mapping agent ID → display name. Loaded on server start, saved after each change. The `~/.ronin/` directory is created on first save if it doesn't exist.

```json
{
  "Mac.localdomain-8f2a": "Nicolas MacBook",
  "WIN-SERVER-3b1c": "Office Desktop"
}
```

**Why over SQLite:** A flat JSON map is sufficient for ~50 entries. No query needs, no schema migrations, human-editable with a text editor. SQLite would be overkill.

**Why `~/.ronin/` over project directory:** The alias file is user data, not project configuration. It belongs in the user's home directory, matching the agent's `~/.ronin-agent-id` pattern.

### 2. AliasStore as a standalone type

A new `AliasStore` struct in `internal/server/aliases.go` with `Load()`, `Save()`, `Get(id)`, `Set(id, name)`, `Delete(id)` methods. The Server holds an `*AliasStore` and passes a rename callback to the TUI, same pattern as the existing `dismiss` callback.

**Why a callback over direct access:** The TUI shouldn't know about file I/O. A `rename func(id, name string)` callback keeps the TUI decoupled from persistence, matching the existing `dismiss func(id string)` pattern.

### 3. Footer-bar text input for rename UX

When the user presses `r` on a selected agent, the footer bar transforms into a text input pre-filled with the current alias (or hostname if no alias). Enter confirms, Esc cancels. The input uses bubbletea's `textinput` bubble.

```
Before:  [Enter] Detail  [s] Shell  ... [r] Rename  [q] Quit
During:  Rename: Nicolas MacBook█                    [Enter] OK  [Esc] Cancel
After:   [Enter] Detail  [s] Shell  ... [r] Rename  [q] Quit
```

**Why footer-bar over popup:** Simpler to implement (no overlay math), follows the vim `:command` pattern, and the footer area is already available. The textinput bubble handles cursor, backspace, and all editing natively.

### 4. Alias integrated into AgentInfo display name

Add a `displayName(agent)` helper that returns the alias if set, otherwise the hostname. Used in dashboard `formatRow()` and detail panel title. The detail view's info section always shows the raw hostname regardless of alias.

**Why not add Alias field to AgentInfo:** The alias is display-layer concern, not agent data. The AliasStore is queried at render time via the rename callback pattern, or the alias is resolved in the TUI model. Keeping it separate avoids coupling persistence into the registry.

Actually, for simplicity: add an `Alias` field to `AgentInfo` and have the registry populate it from the AliasStore on register/update. This avoids passing the store to every render function.

## Risks / Trade-offs

- **First persistence = first file I/O errors** → `Save()` errors are logged but don't crash. `Load()` on a missing file returns an empty map (not an error). Corrupted JSON logs a warning and starts fresh.
- **Concurrent access** → The AliasStore uses a mutex since the TUI and server goroutines could both access it. Simple and sufficient for single-process use.
- **Alias survives agent deletion** → If an agent is dismissed and later reconnects with the same ID, the alias is preserved. Stale aliases for permanently removed agents accumulate but are harmless at ~50 device scale.
