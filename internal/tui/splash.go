package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Boot sequence phases
const (
	bootTicksPerLine = 3
	bootNumLines     = 4
	bootPhaseBanner  = 4                                     // ticks 0-3: banner visible
	bootPhaseOnline  = bootPhaseBanner + bootNumLines*bootTicksPerLine // after all lines
	bootPhaseDone    = bootPhaseOnline + 3                   // hold "SYSTEM ONLINE" for a beat
)

type bootLine struct {
	text    string
	useDots bool
}

var bootLines = []bootLine{
	{"Initializing WebSocket server", true},
	{"Loading agent registry", true},
	{"Starting offline detector", true},
	{"Binding localhost:9090", true},
}

func renderSplash(width, height, phase int) string {
	var b strings.Builder

	// Top padding — center vertically
	totalLines := 3 + 1 + bootNumLines + 2 + 1 // banner(3) + gap + lines + gap + online
	topPad := (height - totalLines) / 2
	if topPad < 2 {
		topPad = 2
	}
	b.WriteString(strings.Repeat("\n", topPad))

	// Banner
	var banner string
	if width >= 60 {
		banner = SplashText.Render(AsciiBanner)
	} else {
		banner = SplashText.Render("RONIN")
	}
	centered := lipgloss.NewStyle().Width(width).Align(lipgloss.Center)
	b.WriteString(centered.Render(banner))
	b.WriteString("\n")

	// Version line
	version := ClockStyle.Render("v0.1.0")
	b.WriteString(centered.Render(version))
	b.WriteString("\n\n")

	if phase < bootPhaseBanner {
		// Still in banner-only phase, show nothing more
		return b.String()
	}

	// Boot lines — left-aligned as a block, centered in terminal
	maxLineLen := 0
	for _, line := range bootLines {
		l := 4 + len(line.text) + 1 + bootTicksPerLine*3 + 3 // "[OK] " + text + dots + " OK"
		if l > maxLineLen {
			maxLineLen = l
		}
	}
	blockPad := (width - maxLineLen) / 2
	if blockPad < 0 {
		blockPad = 0
	}
	indent := strings.Repeat(" ", blockPad)

	for i, line := range bootLines {
		lineStart := bootPhaseBanner + i*bootTicksPerLine
		lineEnd := lineStart + bootTicksPerLine

		if phase >= lineEnd {
			// Completed line
			dots := strings.Repeat(".", bootTicksPerLine*3)
			text := fmt.Sprintf("[%s] %s %s OK",
				BootLabel.Render("OK"),
				line.text,
				dots)
			b.WriteString(indent + BootOK.Render(text))
			b.WriteString("\n")
		} else if phase >= lineStart {
			// Currently animating
			tick := phase - lineStart
			dots := strings.Repeat(".", (tick+1)*3)
			text := fmt.Sprintf("[%s] %s %s",
				BootLabel.Render(".."),
				line.text,
				dots)
			b.WriteString(indent + BootActive.Render(text))
			b.WriteString("\n")
		} else {
			b.WriteString("\n")
		}
	}

	b.WriteString("\n")

	// SYSTEM ONLINE
	if phase >= bootPhaseOnline {
		online := AccessGranted.Render("  SYSTEM ONLINE  ")
		b.WriteString(centered.Render(online))
	}

	return b.String()
}
