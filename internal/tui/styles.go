package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var (
	ColorGreen   = lipgloss.Color("#39FF14")
	ColorCyan    = lipgloss.Color("#00FFFF")
	ColorDim     = lipgloss.Color("#555555")
	ColorWhite   = lipgloss.Color("#FFFFFF")
	ColorRed     = lipgloss.Color("#FF3333")
	ColorYellow  = lipgloss.Color("#FFD700")
	ColorMagenta = lipgloss.Color("#FF2975")
	ColorAmber   = lipgloss.Color("#FFAF00")
	ColorBg      = lipgloss.Color("#0A0A0A")

	TitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorGreen).
			Background(ColorBg).
			Padding(0, 1)

	StatusOnline = lipgloss.NewStyle().
			Foreground(ColorGreen)

	StatusOffline = lipgloss.NewStyle().
			Foreground(ColorDim)

	StatusAlert = lipgloss.NewStyle().
			Foreground(ColorMagenta)

	SelectedRow = lipgloss.NewStyle().
			Background(lipgloss.Color("#1A1A2E")).
			Foreground(ColorWhite).
			Bold(true)

	SelectedGlow = lipgloss.NewStyle().
			Background(lipgloss.Color("#1A1A2E")).
			Foreground(ColorGreen).
			Bold(true)

	NormalRow = lipgloss.NewStyle().
			Foreground(ColorWhite)

	HeaderRow = lipgloss.NewStyle().
			Foreground(ColorGreen).
			Bold(true)

	FooterStyle = lipgloss.NewStyle().
			Foreground(ColorDim).
			Padding(0, 1)

	FooterKey = lipgloss.NewStyle().
			Foreground(ColorGreen).
			Bold(true)

	FooterDesc = lipgloss.NewStyle().
			Foreground(ColorDim)

	CountOnline = lipgloss.NewStyle().
			Foreground(ColorGreen).
			Bold(true)

	CountOffline = lipgloss.NewStyle().
			Foreground(ColorDim)

	// Panel styles
	PanelBorder = lipgloss.RoundedBorder()

	PanelStyle = lipgloss.NewStyle().
			Border(PanelBorder).
			BorderForeground(ColorGreen).
			PaddingLeft(1).
			PaddingRight(1)

	PanelTitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorGreen)

	// Metric color thresholds
	MetricGreen = lipgloss.NewStyle().
			Foreground(ColorGreen)

	MetricYellow = lipgloss.NewStyle().
			Foreground(ColorYellow)

	MetricRed = lipgloss.NewStyle().
			Foreground(ColorRed)

	// Resource data readout (amber CRT tone)
	DataBar = lipgloss.NewStyle().
		Foreground(ColorAmber)

	DataValue = lipgloss.NewStyle().
			Foreground(ColorAmber).
			Bold(true)

	DataSpark = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#CC8800"))

	// Clock style
	ClockStyle = lipgloss.NewStyle().
			Foreground(ColorDim)

	// Splash / boot styles
	SplashText = lipgloss.NewStyle().
			Foreground(ColorGreen).
			Bold(true)

	BootOK = lipgloss.NewStyle().
		Foreground(ColorGreen)

	BootActive = lipgloss.NewStyle().
			Foreground(ColorWhite).
			Bold(true)

	BootLabel = lipgloss.NewStyle().
			Foreground(ColorGreen).
			Bold(true)

	// Log event styles
	LogTimestamp = lipgloss.NewStyle().
			Foreground(ColorDim)

	LogDetail = lipgloss.NewStyle().
			Foreground(ColorDim)

	LogBadge = lipgloss.NewStyle().
			Foreground(ColorGreen).
			Bold(true)

	// Matrix screensaver trail gradients (green, amber, red, grey)
	TrailHead = lipgloss.NewStyle().
			Foreground(ColorWhite).
			Bold(true)

	TrailBright = lipgloss.NewStyle().
			Foreground(ColorGreen)

	TrailMid = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#00AA00"))

	TrailDim = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#005500"))

	TrailAmberHead = lipgloss.NewStyle().
				Foreground(ColorWhite).
				Bold(true)

	TrailAmberBright = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#FFAA00"))

	TrailAmberMid = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#AA7700"))

	TrailAmberDim = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#554400"))

	TrailRedHead = lipgloss.NewStyle().
			Foreground(ColorWhite).
			Bold(true)

	TrailRedBright = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#FF3333"))

	TrailRedMid = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#AA2222"))

	TrailRedDim = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#551111"))

	TrailGreyHead = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#888888"))

	TrailGreyBright = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#666666"))

	TrailGreyMid = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#444444"))

	TrailGreyDim = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#222222"))

	// Hacking animation styles
	HackingOK = lipgloss.NewStyle().
			Foreground(ColorGreen)

	HackingActive = lipgloss.NewStyle().
			Foreground(ColorWhite).
			Bold(true)

	HackingCommand = lipgloss.NewStyle().
			Foreground(ColorGreen).
			Bold(true).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(ColorGreen).
			Padding(0, 2)

	AccessGranted = lipgloss.NewStyle().
			Foreground(ColorGreen).
			Bold(true).
			Background(lipgloss.Color("#003300"))
)

const AsciiBanner = `██▀▀█ █▀▀█ █▀▀▄ ▀█▀ █▀▀▄
█▄▄▀ █  █ █  █  █  █  █
▀ ▀▀ ▀▀▀▀ ▀  ▀ ▀▀▀ ▀  ▀`

// footerBinding renders a single keybinding for the footer bar.
// Key part is cyan bold, description is dim.
func footerBinding(key, desc string) string {
	return FooterKey.Render("["+key+"]") + FooterDesc.Render(" "+desc)
}

// footerBar renders a full footer from keybinding pairs.
func footerBar(bindings ...string) string {
	// bindings come in pairs: key, desc, key, desc, ...
	var parts []string
	for i := 0; i+1 < len(bindings); i += 2 {
		parts = append(parts, footerBinding(bindings[i], bindings[i+1]))
	}
	return " " + strings.Join(parts, "   ")
}

// sectionLabel renders a border line with an embedded label.
// isConnected=true uses ├...┤ (connects to panel above), false uses ╭...╮.
func sectionLabel(label string, innerWidth int, isConnected bool) string {
	var lCorner, rCorner string
	if isConnected {
		lCorner, rCorner = "├", "┤"
	} else {
		lCorner, rCorner = "╭", "╮"
	}
	tag := fmt.Sprintf("[ %s ]", label)
	totalWidth := innerWidth + 2
	// Corners and ─ are each 1 display cell wide (but multi-byte in UTF-8)
	fillLen := totalWidth - 1 - 1 - len(tag) - 1
	if fillLen < 0 {
		fillLen = 0
	}
	line := lCorner + "─" + tag + strings.Repeat("─", fillLen) + rCorner
	return lipgloss.NewStyle().Foreground(ColorGreen).Render(line)
}

// formatClock renders a time string with blinking colons.
// When blinkOff is true, colons in the time portion are replaced with spaces.
func formatClock(date, timePart string, blinkOff bool) string {
	if blinkOff {
		timePart = strings.ReplaceAll(timePart, ":", " ")
	}
	return date + " " + timePart
}
