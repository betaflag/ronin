package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/betaflag/ronin/internal/server"
	"github.com/charmbracelet/lipgloss"
)

var sparkBlocks = []rune{'▁', '▂', '▃', '▄', '▅', '▆', '▇', '█'}

func sparkline(values []float64) string {
	if len(values) == 0 {
		return ""
	}
	var b strings.Builder
	for _, v := range values {
		idx := int(v / 100.0 * float64(len(sparkBlocks)))
		if idx >= len(sparkBlocks) {
			idx = len(sparkBlocks) - 1
		}
		if idx < 0 {
			idx = 0
		}
		b.WriteRune(sparkBlocks[idx])
	}
	return b.String()
}

func progressBar(pct float64, width int) string {
	if width <= 0 {
		width = 20
	}
	filled := int(pct/100.0*float64(width) + 0.5)
	if filled > width {
		filled = width
	}
	if filled < 0 {
		filled = 0
	}
	return strings.Repeat("█", filled) + strings.Repeat("░", width-filled)
}

func formatUptime(secs int64) string {
	if secs <= 0 {
		return "—"
	}
	days := secs / 86400
	hours := (secs % 86400) / 3600
	mins := (secs % 3600) / 60

	if days > 0 {
		return fmt.Sprintf("%dd %dh", days, hours)
	}
	if hours > 0 {
		return fmt.Sprintf("%dh %dm", hours, mins)
	}
	return fmt.Sprintf("%dm", mins)
}

func formatDeviceName(agent server.AgentInfo) string {
	if agent.ModelName != "" {
		return agent.ModelName
	}
	if agent.ModelID != "" {
		if agent.Manufacturer != "" {
			return agent.Manufacturer + " " + agent.ModelID
		}
		return agent.ModelID
	}
	return ""
}

func formatIdleTime(secs int64) string {
	if secs <= 0 {
		return "0s"
	}
	days := secs / 86400
	hours := (secs % 86400) / 3600
	mins := (secs % 3600) / 60
	s := secs % 60

	if days > 0 {
		return fmt.Sprintf("%dd %dh", days, hours)
	}
	if hours > 0 {
		return fmt.Sprintf("%dh %dm", hours, mins)
	}
	if mins > 0 {
		return fmt.Sprintf("%dm", mins)
	}
	return fmt.Sprintf("%ds", s)
}

func renderInfoContent(agent server.AgentInfo, width int) string {
	var b strings.Builder

	statusStr := StatusOnline.Render("● online")
	if agent.Status != "online" {
		statusStr = StatusOffline.Render("○ offline")
	}

	osDisplay := agent.OS
	if agent.PlatformName != "" {
		osDisplay = agent.PlatformName
	}

	// 3-column grid with ANSI-aware padding
	avail := width - 2 // subtract leading indent
	col := avail / 3
	useColumns := col >= 22

	// pad right-pads content to w visible characters, accounting for ANSI codes
	pad := func(content string, w int) string {
		if !useColumns {
			return content + "  "
		}
		visible := lipgloss.Width(content)
		if visible < w {
			return content + strings.Repeat(" ", w-visible)
		}
		return content
	}

	cell := func(label, value string, w int) string {
		return pad(HeaderRow.Render(label)+"  "+value, w)
	}

	// Line 1 — System
	b.WriteString("  ")
	b.WriteString(cell("OS", osDisplay, col))
	b.WriteString(cell("Arch", agent.Arch, col))
	b.WriteString(HeaderRow.Render("IP") + "  " + agent.IP)
	b.WriteString("\n")

	// Line 2 — Network
	publicIP := agent.PublicIP
	if publicIP == "" {
		publicIP = "—"
	}
	location := formatLocation(agent.City, agent.Country)
	b.WriteString("  ")
	b.WriteString(cell("WAN", publicIP, 2*col))
	b.WriteString(HeaderRow.Render("Location") + "  " + location)
	b.WriteString("\n")

	// Line 3 — Device (conditional, spans col1+col2 for device name)
	deviceName := formatDeviceName(agent)
	if deviceName != "" || agent.SerialNumber != "" {
		b.WriteString("  ")
		if deviceName != "" && agent.SerialNumber != "" {
			b.WriteString(cell("Device", deviceName, 2*col))
			b.WriteString(HeaderRow.Render("S/N") + "  " + agent.SerialNumber)
		} else if deviceName != "" {
			b.WriteString(HeaderRow.Render("Device") + "  " + deviceName)
		} else {
			b.WriteString(HeaderRow.Render("S/N") + "  " + agent.SerialNumber)
		}
		b.WriteString("\n")
	}

	// Line 4 — Agent status
	versionStr := "—"
	if agent.Version != "" {
		versionStr = "v" + agent.Version
	}
	b.WriteString("  ")
	b.WriteString(cell("Status", statusStr, col))
	b.WriteString(cell("Version", versionStr, col))
	b.WriteString(HeaderRow.Render("Uptime") + "  " + formatUptime(agent.UptimeSecs))
	b.WriteString("\n")

	// Line 5 — User activity
	lastLogin := agent.LastLogin
	if lastLogin == "" {
		lastLogin = "—"
	}
	b.WriteString("  ")
	b.WriteString(cell("User", lastLogin, 2*col))
	b.WriteString(HeaderRow.Render("Idle") + "  " + formatIdleTime(agent.IdleSecs))

	return b.String()
}

func renderResourcesContent(agent server.AgentInfo) string {
	var b strings.Builder
	b.WriteString("\n")

	barWidth := 40
	// Indent: "  " + "DISK" + "  " = 8 visible chars before the bar
	sparkIndent := "        "

	type metric struct {
		label string
		pct   float64
		hist  []float64
	}

	metrics := []metric{
		{"CPU ", agent.CPUPct, agent.CPUHist.Values()},
		{"MEM ", agent.MemPct, agent.MemHist.Values()},
		{"DISK", agent.DiskPct, agent.DiskHist.Values()},
	}

	for i, m := range metrics {
		var pctLabel string
		var bar string
		if agent.Status == "online" {
			pctLabel = fmt.Sprintf("%4.0f%%", m.pct)
			bar = progressBar(m.pct, barWidth)
		} else {
			pctLabel = "   —"
			bar = progressBar(0, barWidth)
		}

		barLine := fmt.Sprintf("  %s  %s  %s",
			HeaderRow.Render(m.label),
			DataBar.Render(bar),
			DataValue.Render(pctLabel))
		b.WriteString(barLine)
		b.WriteString("\n")

		if len(m.hist) > 0 {
			// Cap sparkline width to match the progress bar
			hist := m.hist
			if len(hist) > barWidth {
				hist = hist[len(hist)-barWidth:]
			}
			spark := sparkline(hist)
			dur := len(m.hist) * 30 / 60
			sparkLine := fmt.Sprintf("%s%s  %s",
				sparkIndent,
				DataSpark.Render(spark),
				CountOffline.Render(fmt.Sprintf("%dm", dur)))
			b.WriteString(sparkLine)
			b.WriteString("\n")
		}

		// Blank line between metrics, but not after the last one
		if i < len(metrics)-1 {
			b.WriteString("\n")
		}
	}

	return b.String()
}

func formatScanAge(ts string) string {
	if ts == "" {
		return "—"
	}
	t, err := time.Parse(time.RFC3339, ts)
	if err != nil {
		return "—"
	}
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh", int(d.Hours()))
	default:
		return fmt.Sprintf("%dd", int(d.Hours()/24))
	}
}

func renderComplianceContent(agent server.AgentInfo) string {
	var b strings.Builder

	// Updates line
	if agent.PendingUpdates < 0 {
		b.WriteString(fmt.Sprintf("  %s  Updates:     %s",
			HeaderRow.Render("UPD "),
			CountOffline.Render("… scanning")))
	} else if agent.PendingUpdates == 0 {
		scanAge := formatScanAge(agent.ComplianceTS)
		b.WriteString(fmt.Sprintf("  %s  Updates:     %s  %s",
			HeaderRow.Render("UPD "),
			StatusOnline.Render("● 0 pending"),
			CountOffline.Render(fmt.Sprintf("(scanned %s)", scanAge))))
	} else {
		scanAge := formatScanAge(agent.ComplianceTS)
		b.WriteString(fmt.Sprintf("  %s  Updates:     %s  %s",
			HeaderRow.Render("UPD "),
			StatusAlert.Render(fmt.Sprintf("▲ %d pending", agent.PendingUpdates)),
			CountOffline.Render(fmt.Sprintf("(scanned %s)", scanAge))))
	}
	b.WriteString("\n")

	// Encryption line
	if agent.DiskEncrypted {
		b.WriteString(fmt.Sprintf("  %s  Encryption:  %s",
			HeaderRow.Render("ENC "),
			StatusOnline.Render("● ON")))
	} else {
		b.WriteString(fmt.Sprintf("  %s  Encryption:  %s",
			HeaderRow.Render("ENC "),
			StatusAlert.Render("▲ OFF")))
	}
	b.WriteString("\n")

	// Firewall line
	if agent.FirewallOn {
		b.WriteString(fmt.Sprintf("  %s  Firewall:    %s",
			HeaderRow.Render("FW  "),
			StatusOnline.Render("● ON")))
	} else {
		b.WriteString(fmt.Sprintf("  %s  Firewall:    %s",
			HeaderRow.Render("FW  "),
			StatusAlert.Render("▲ OFF")))
	}
	b.WriteString("\n")

	return b.String()
}

func renderDetail(agent server.AgentInfo, width, height int, clock time.Time, confirmQuit bool) string {
	// Flat fallback for narrow terminals
	if width > 0 && width < 60 {
		return renderDetailFlat(agent, width, clock)
	}

	innerWidth := width - 4
	if innerWidth < 20 {
		innerWidth = 20
	}

	// Info panel (fixed height)
	infoContent := renderInfoContent(agent, innerWidth)
	infoPanel := PanelStyle.Copy().
		Width(innerWidth).
		BorderTop(true).
		BorderBottom(false).
		BorderLeft(true).
		BorderRight(true).
		Render(infoContent)
	infoPanelH := lipgloss.Height(infoPanel)

	// Header with display name + blinking clock
	titleName := agent.Hostname
	if agent.Alias != "" {
		titleName = agent.Alias
	}
	title := PanelTitleStyle.Render(fmt.Sprintf(" %s ", titleName))
	blinkOff := clock.Second()%2 != 0
	clockStr := ClockStyle.Render(formatClock(clock.Format("2006-01-02"), clock.Format("15:04:05"), blinkOff))
	header := title + "    " + clockStr

	var footer string
	if confirmQuit {
		footer = StatusAlert.Render("  QUIT? ") + footerBar("y", "Confirm", "any", "Cancel")
	} else {
		footer = footerBar("Esc", "Back", "s", "Shell", "u", "Update", "q", "Quit")
	}
	footerH := lipgloss.Height(footer)

	// Compliance section label + panel
	complianceLabel := sectionLabel("COMPLIANCE", innerWidth, true)
	complianceContent := renderComplianceContent(agent)
	compliancePanel := PanelStyle.Copy().
		Width(innerWidth).
		BorderTop(false).
		BorderBottom(true).
		BorderLeft(true).
		BorderRight(true).
		Render(complianceContent)
	compliancePanelH := lipgloss.Height(compliancePanel) + 1 // +1 for label

	// Resources section label + panel expands to fill remaining height
	resourcesLabel := sectionLabel("RESOURCES", innerWidth, true)
	remaining := height - 1 - infoPanelH - compliancePanelH - footerH - 1 // 1 for header line, 1 for scroll margin
	resourcesContentH := remaining - 2                                     // label + bottom border (no top border)
	if resourcesContentH < 5 {
		resourcesContentH = 5
	}

	resourcesContent := renderResourcesContent(agent)
	resourcesPanel := PanelStyle.Copy().
		Width(innerWidth).
		Height(resourcesContentH).
		BorderTop(false).
		BorderBottom(false).
		BorderLeft(true).
		BorderRight(true).
		Render(resourcesContent)

	return lipgloss.JoinVertical(lipgloss.Left,
		header,
		infoPanel,
		resourcesLabel,
		resourcesPanel,
		complianceLabel,
		compliancePanel,
		footer,
	)
}

func renderDetailFlat(agent server.AgentInfo, width int, clock time.Time) string {
	var b strings.Builder

	flatName := agent.Hostname
	if agent.Alias != "" {
		flatName = agent.Alias
	}
	title := TitleStyle.Render(fmt.Sprintf(" %s ", flatName))
	b.WriteString(title)
	b.WriteString("  ")
	blinkOff := clock.Second()%2 != 0
	b.WriteString(ClockStyle.Render(formatClock("", clock.Format("15:04:05"), blinkOff)))
	b.WriteString("\n")
	b.WriteString(renderInfoContent(agent, width))
	b.WriteString("\n\n")
	b.WriteString(renderResourcesContent(agent))
	b.WriteString(renderComplianceContent(agent))
	b.WriteString("\n")
	b.WriteString(footerBar("Esc", "Back", "s", "Shell", "u", "Update", "q", "Quit"))

	return b.String()
}
