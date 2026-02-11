package tui

import (
	"fmt"
	"math/rand"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Each hack line takes ticksPerLine ticks. Total animation:
// 5 lines * 5 ticks + 2 extra phases (granted, command) = 27 ticks * 100ms ≈ 2.7s
const (
	ticksPerLine = 5
	numLines     = 5
	// Phase numbers: 0..24 = lines, 25 = granted, 26 = command, 27 = done
	hackPhaseGranted = numLines * ticksPerLine
	hackPhaseCommand = hackPhaseGranted + 1
	hackPhaseDone    = hackPhaseCommand + 1
)

type hackLine struct {
	prefix  string
	useDots bool // false = use random hex
}

var hackLines = []hackLine{
	{"> ESTABLISHING SECURE TUNNEL", true},
	{"> NEGOTIATING ENCRYPTION", false},
	{"> AUTHENTICATING BEARER TOKEN", true},
	{"> OPENING BIDIRECTIONAL CHANNEL", true},
	{"> SPAWNING REMOTE SHELL", true},
}

func centerLine(s string, visibleWidth, totalWidth int) string {
	pad := (totalWidth - visibleWidth) / 2
	if pad < 0 {
		pad = 0
	}
	prefix := strings.Repeat(" ", pad)
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		if line != "" {
			lines[i] = prefix + line
		}
	}
	return strings.Join(lines, "\n")
}

func renderHacking(phase int, port int, shellErr error, width, height int) string {
	var b strings.Builder

	// Top padding
	topPad := height/2 - 8
	if topPad < 2 {
		topPad = 2
	}
	b.WriteString(strings.Repeat("\n", topPad))

	// Find the longest completed line for consistent left-alignment as a block
	maxLineLen := 0
	for _, line := range hackLines {
		suffix := genDots(ticksPerLine, line.useDots)
		lineLen := len(line.prefix) + 1 + len(suffix) + 3 // prefix + space + suffix + " OK"
		if lineLen > maxLineLen {
			maxLineLen = lineLen
		}
	}
	blockPad := (width - maxLineLen) / 2
	if blockPad < 0 {
		blockPad = 0
	}
	indent := strings.Repeat(" ", blockPad)

	// Render completed and current lines (left-aligned as a block)
	for i, line := range hackLines {
		lineStart := i * ticksPerLine
		lineEnd := lineStart + ticksPerLine

		if phase >= lineEnd {
			suffix := genDots(ticksPerLine, line.useDots)
			text := line.prefix + " " + suffix + " OK"
			b.WriteString(indent + HackingOK.Render(text))
			b.WriteString("\n")
		} else if phase >= lineStart {
			tick := phase - lineStart
			suffix := genPartialDots(tick, ticksPerLine, line.useDots)
			text := line.prefix + " " + suffix
			b.WriteString(indent + HackingActive.Render(text))
			b.WriteString("\n")
		} else {
			b.WriteString("\n")
		}
	}

	b.WriteString("\n")

	// Access granted banner
	if phase >= hackPhaseGranted {
		bannerText := "  ACCESS GRANTED  "
		granted := AccessGranted.Render(bannerText)
		b.WriteString(centerLine(granted, len(bannerText), width))
		b.WriteString("\n\n")
	} else {
		b.WriteString("\n\n")
	}

	// SSH command
	if phase >= hackPhaseCommand {
		if shellErr != nil {
			errText := fmt.Sprintf("Error: %v", shellErr)
			rendered := StatusAlert.Render(errText)
			b.WriteString(centerLine(rendered, lipgloss.Width(rendered), width))
			b.WriteString("\n")
		} else if port > 0 {
			cmd := fmt.Sprintf("ssh -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null -p %d localhost", port)
			rendered := HackingCommand.Render(cmd)
			b.WriteString(centerLine(rendered, lipgloss.Width(rendered), width))
			b.WriteString("\n")
		} else {
			waitText := "Waiting for tunnel..."
			rendered := HackingActive.Render(waitText)
			b.WriteString(centerLine(rendered, lipgloss.Width(rendered), width))
			b.WriteString("\n")
		}
	}

	b.WriteString("\n")
	footerText := footerBar("Esc", "Back")
	b.WriteString(centerLine(footerText, lipgloss.Width(footerText), width))

	return b.String()
}

func genDots(count int, useDots bool) string {
	if useDots {
		return strings.Repeat(".", count*3)
	}
	return "[" + genHexBytes() + "]"
}

func genPartialDots(current, total int, useDots bool) string {
	if useDots {
		return strings.Repeat(".", (current+1)*3)
	}
	return "[" + genHexBytes() + "]"
}

func genHexBytes() string {
	var b strings.Builder
	for i := 0; i < 6; i++ {
		b.WriteString(fmt.Sprintf("%02x", rand.Intn(256)))
	}
	return b.String()
}
