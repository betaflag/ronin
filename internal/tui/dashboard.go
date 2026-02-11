package tui

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/betaflag/ronin/internal/server"
	"github.com/charmbracelet/lipgloss"
)

func renderBanner(width int) string {
	if width >= 80 {
		return lipgloss.NewStyle().PaddingLeft(2).Render(SplashText.Render(AsciiBanner))
	}
	return TitleStyle.Render(" RONIN ")
}

func miniBar(pct float64) string {
	const barLen = 5
	filled := int(pct/100.0*float64(barLen) + 0.5)
	if filled > barLen {
		filled = barLen
	}
	if filled < 0 {
		filled = 0
	}
	bar := strings.Repeat("█", filled) + strings.Repeat("░", barLen-filled)
	switch {
	case pct > 80:
		return MetricRed.Render(bar)
	case pct >= 50:
		return DataValue.Render(bar)
	default:
		return DataBar.Render(bar)
	}
}

func renderReadouts(agents []server.AgentInfo, clock time.Time, serverAddr, version string) string {
	online, offline := countStatus(agents)

	nodesLine := fmt.Sprintf("%s  %s  %s",
		ClockStyle.Render("NODES"),
		CountOnline.Render(fmt.Sprintf("● %d online", online)),
		CountOffline.Render(fmt.Sprintf("○ %d offline", offline)),
	)

	uplinkLine := fmt.Sprintf("%s  %s",
		ClockStyle.Render("UPLINK"),
		NormalRow.Render("ws://"+serverAddr),
	)

	blinkOff := clock.Second()%2 != 0
	timeStr := formatClock(clock.Format("2006-01-02"), clock.Format("15:04:05"), blinkOff)
	timeLine := fmt.Sprintf("%s  %s  %s",
		ClockStyle.Render("  TIME"),
		ClockStyle.Render(timeStr),
		CountOffline.Render(version),
	)

	return lipgloss.JoinVertical(lipgloss.Right, nodesLine, uplinkLine, timeLine)
}

func renderHeaderPanel(agents []server.AgentInfo, width int, clock time.Time, serverAddr, version string) string {
	innerWidth := width - 4
	if innerWidth < 20 {
		innerWidth = 20
	}

	banner := renderBanner(width)
	bannerW := lipgloss.Width(banner)
	readoutsW := innerWidth - bannerW - 4 // 2 gap + 2 right padding
	if readoutsW < 20 {
		readoutsW = 20
	}

	readouts := lipgloss.NewStyle().
		Width(readoutsW).
		Align(lipgloss.Right).
		Render(renderReadouts(agents, clock, serverAddr, version))

	content := lipgloss.JoinHorizontal(lipgloss.Top, banner, "  ", readouts)

	return PanelStyle.Copy().
		Width(innerWidth).
		BorderTop(true).
		BorderBottom(false).
		BorderLeft(true).
		BorderRight(true).
		Render(content)
}

func renderFleetPanel(agents []server.AgentInfo, cursor int, width int, panelHeight int) string {
	sorted := sortAgents(agents)

	innerWidth := width - 4
	if innerWidth < 20 {
		innerWidth = 20
	}

	// Section label replaces the top border
	label := sectionLabel("FLEET", innerWidth, true)

	var b strings.Builder
	b.WriteString("\n")

	header := fmt.Sprintf("  %-18s %-12s %-16s %-5s  %-5s  %-5s %-3s",
		"HOST", "OS", "LOCATION", "CPU", "MEM", "DISK", "CMP")
	b.WriteString(HeaderRow.Render(header))
	b.WriteString("\n")

	if len(sorted) == 0 {
		b.WriteString(lipgloss.NewStyle().Foreground(ColorDim).Padding(0, 2).Render("No agents connected"))
		b.WriteString("\n")
	}

	for i, a := range sorted {
		if i == cursor {
			b.WriteString(formatSelectedRow(a))
		} else {
			b.WriteString(NormalRow.Render("  " + formatRow(a)))
		}
		b.WriteString("\n")
	}

	content := b.String()

	contentHeight := panelHeight - 2 // label line + no bottom border
	if contentHeight < 3 {
		contentHeight = 3
	}

	panel := PanelStyle.Copy().
		Width(innerWidth).
		Height(contentHeight).
		BorderTop(false).
		BorderBottom(false).
		BorderLeft(true).
		BorderRight(true).
		Render(content)

	return lipgloss.JoinVertical(lipgloss.Left, label, panel)
}

func resolveAgentName(id string, agents []server.AgentInfo) string {
	for _, a := range agents {
		if a.ID == id {
			return displayName(a)
		}
	}
	return id
}

func renderLogPanel(events []server.Event, agents []server.AgentInfo, width int, panelHeight int) string {
	innerWidth := width - 4
	if innerWidth < 20 {
		innerWidth = 20
	}

	// Section label replaces the top border
	label := sectionLabel("EVENTS", innerWidth, false)

	contentHeight := panelHeight - 2 // label + bottom border
	if contentHeight < 3 {
		contentHeight = 3
	}

	var b strings.Builder
	b.WriteString("\n")

	maxLines := contentHeight
	if len(events) == 0 {
		b.WriteString(lipgloss.NewStyle().Foreground(ColorDim).Render("  Waiting for agents..."))
		b.WriteString("\n")
	} else {
		n := len(events)
		if n > maxLines {
			n = maxLines
		}
		for i := 0; i < n; i++ {
			e := events[i]
			ts := LogTimestamp.Render(e.Timestamp.Format("15:04:05"))
			var indicator string
			switch e.Type {
			case "connect":
				indicator = StatusOnline.Render("●")
			case "disconnect":
				indicator = StatusOffline.Render("○")
			case "heartbeat":
				indicator = StatusOnline.Render("●")
			case "alert":
				indicator = StatusAlert.Render("▲")
			default:
				indicator = " "
			}
			agent := NormalRow.Render(fmt.Sprintf("%-18s", truncate(resolveAgentName(e.AgentID, agents), 18)))
			evType := LogBadge.Render(fmt.Sprintf("[%-10s]", strings.ToUpper(e.Type)))
			detail := DataBar.Render(e.Detail)
			b.WriteString(fmt.Sprintf("  %s  %s  %s %s %s\n", ts, indicator, agent, evType, detail))
		}
	}

	content := b.String()

	panel := PanelStyle.Copy().
		Width(innerWidth).
		Height(contentHeight).
		BorderTop(false).
		BorderBottom(true).
		BorderLeft(true).
		BorderRight(true).
		Render(content)

	return lipgloss.JoinVertical(lipgloss.Left, label, panel)
}

func renderDashboard(agents []server.AgentInfo, cursor int, width, height int, clock time.Time, events []server.Event, confirmQuit bool, renameFooter string, serverAddr, version string) string {
	// Flat fallback for narrow terminals
	if width > 0 && width < 60 {
		return renderDashboardFlat(agents, cursor, width, clock)
	}

	header := renderHeaderPanel(agents, width, clock, serverAddr, version)
	headerH := lipgloss.Height(header)

	var footer string
	if renameFooter != "" {
		footer = renameFooter
	} else if confirmQuit {
		footer = StatusAlert.Render("  QUIT? ") + footerBar("y", "Confirm", "any", "Cancel")
	} else {
		sorted := sortAgents(agents)
		canDismiss := cursor < len(sorted) && sorted[cursor].Status == "offline"
		if canDismiss {
			footer = footerBar("Enter", "Detail", "s", "Shell", "d", "Dismiss", "r", "Rename", "m", "Matrix", "q", "Quit")
		} else {
			footer = footerBar("Enter", "Detail", "s", "Shell", "r", "Rename", "m", "Matrix", "q", "Quit")
		}
	}
	footerH := lipgloss.Height(footer)

	remaining := height - headerH - footerH - 1
	if remaining < 10 {
		remaining = 10
	}

	// Log panel gets fixed allocation (content + label + bottom border)
	logH := 9
	if logH > remaining/2 {
		logH = remaining / 2
	}

	// Fleet panel gets the rest
	fleetH := remaining - logH

	fleet := renderFleetPanel(agents, cursor, width, fleetH)
	log := renderLogPanel(events, agents, width, logH)

	return lipgloss.JoinVertical(lipgloss.Left, header, fleet, log, footer)
}

func renderDashboardFlat(agents []server.AgentInfo, cursor int, width int, clock time.Time) string {
	var b strings.Builder

	title := TitleStyle.Render(" RONIN ")
	b.WriteString(title)
	b.WriteString("  ")
	blinkOff := clock.Second()%2 != 0
	b.WriteString(ClockStyle.Render(formatClock("", clock.Format("15:04:05"), blinkOff)))
	b.WriteString("\n")

	online, offline := countStatus(agents)
	statusBar := fmt.Sprintf("  %s  %s",
		CountOnline.Render(fmt.Sprintf("● %d online", online)),
		CountOffline.Render(fmt.Sprintf("○ %d offline", offline)),
	)
	b.WriteString(statusBar)
	b.WriteString("\n\n")

	sorted := sortAgents(agents)

	header := fmt.Sprintf("  %-16s %-5s  %-5s  %-5s %-3s", "HOST", "CPU", "MEM", "DISK", "CMP")
	b.WriteString(HeaderRow.Render(header))
	b.WriteString("\n")

	for i, a := range sorted {
		row := formatRowCompact(a)
		if i == cursor {
			b.WriteString(SelectedRow.Render("▶ " + row))
		} else {
			b.WriteString(NormalRow.Render("  " + row))
		}
		b.WriteString("\n")
	}

	b.WriteString(footerBar("Enter", "Detail", "d", "Dismiss", "q", "Quit"))
	return b.String()
}

func formatRow(a server.AgentInfo) string {
	var cpuStr, memStr, diskStr string

	location := formatLocation(a.City, a.Country)
	osDisplay := a.OS
	if a.PlatformName != "" {
		osDisplay = a.PlatformName
	}

	if a.Status == "online" {
		cpuStr = miniBar(a.CPUPct)
		memStr = miniBar(a.MemPct)
		diskStr = miniBar(a.DiskPct)
	} else {
		cpuStr = CountOffline.Render("  —  ")
		memStr = CountOffline.Render("  —  ")
		diskStr = CountOffline.Render("  —  ")
	}

	return fmt.Sprintf("%-18s %-12s %-16s %s  %s  %s %s",
		truncate(displayName(a), 18),
		truncate(osDisplay, 12),
		truncate(location, 16),
		cpuStr, memStr, diskStr,
		complianceIndicator(a),
	)
}

// formatSelectedRow renders the selected row with a glowing hostname.
func formatSelectedRow(a server.AgentInfo) string {
	var cpuStr, memStr, diskStr string

	location := formatLocation(a.City, a.Country)
	osDisplay := a.OS
	if a.PlatformName != "" {
		osDisplay = a.PlatformName
	}

	if a.Status == "online" {
		cpuStr = miniBar(a.CPUPct)
		memStr = miniBar(a.MemPct)
		diskStr = miniBar(a.DiskPct)
	} else {
		cpuStr = CountOffline.Render("  —  ")
		memStr = CountOffline.Render("  —  ")
		diskStr = CountOffline.Render("  —  ")
	}

	// Indicator + hostname in green glow, rest in selected cyan
	indicator := SelectedGlow.Render("▶ " + fmt.Sprintf("%-18s", truncate(displayName(a), 18)))
	rest := SelectedRow.Render(fmt.Sprintf("%-12s %-16s %s  %s  %s %s",
		truncate(osDisplay, 12),
		truncate(location, 16),
		cpuStr, memStr, diskStr,
		complianceIndicator(a),
	))

	return indicator + rest
}

func formatRowCompact(a server.AgentInfo) string {
	var cpuStr, memStr, diskStr string

	if a.Status == "online" {
		cpuStr = miniBar(a.CPUPct)
		memStr = miniBar(a.MemPct)
		diskStr = miniBar(a.DiskPct)
	} else {
		cpuStr = CountOffline.Render("  —  ")
		memStr = CountOffline.Render("  —  ")
		diskStr = CountOffline.Render("  —  ")
	}

	return fmt.Sprintf("%-16s %s  %s  %s %s",
		truncate(displayName(a), 16),
		cpuStr, memStr, diskStr,
		complianceIndicator(a),
	)
}

func complianceIndicator(a server.AgentInfo) string {
	if a.Status != "online" || a.PendingUpdates < 0 {
		return CountOffline.Render(" — ")
	}
	if a.FirewallOn && a.DiskEncrypted && a.PendingUpdates == 0 {
		return StatusOnline.Render(" ● ")
	}
	return StatusAlert.Render(" ▲ ")
}

func displayName(a server.AgentInfo) string {
	if a.Alias != "" {
		return a.Alias
	}
	return a.Hostname
}

func formatLocation(city, country string) string {
	if city == "" && country == "" {
		return "—"
	}
	if city == "" {
		return country
	}
	if country == "" {
		return city
	}
	return fmt.Sprintf("%s, %s", city, country)
}

func countStatus(agents []server.AgentInfo) (online, offline int) {
	for _, a := range agents {
		if a.Status == "online" {
			online++
		} else {
			offline++
		}
	}
	return
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-1] + "…"
}

func sortAgents(agents []server.AgentInfo) []server.AgentInfo {
	sorted := make([]server.AgentInfo, len(agents))
	copy(sorted, agents)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].Status != sorted[j].Status {
			return sorted[i].Status == "online"
		}
		return displayName(sorted[i]) < displayName(sorted[j])
	})
	return sorted
}
