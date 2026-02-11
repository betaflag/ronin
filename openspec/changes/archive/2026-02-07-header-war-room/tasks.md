## 1. Pass server address and version to TUI

- [x] 1.1 Add `serverAddr` and `version` fields to `tui.Model` and update `NewModel` signature
- [x] 1.2 Pass `srv.Addr` and `Version` from `main.go` to `NewModel`

## 2. Render readout block

- [x] 2.1 Create `renderReadouts` function that builds the 3-line readout block (NODES, UPLINK, TIME) with dim labels and styled values
- [x] 2.2 Right-align the readout block to fill remaining width after the banner

## 3. Rewrite header panel

- [x] 3.1 Rewrite `renderHeaderPanel` to use `lipgloss.JoinHorizontal` with banner left and readouts right
- [x] 3.2 Remove the old status+clock line below the banner

## 4. Verify

- [x] 4.1 Build and verify header renders correctly at wide (>= 80) and narrow (< 80) terminal widths
