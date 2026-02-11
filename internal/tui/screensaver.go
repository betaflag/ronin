package tui

import (
	"math/rand"
	"strings"

	"github.com/betaflag/ronin/internal/server"
	"github.com/charmbracelet/lipgloss"
)

// Half-width katakana (U+FF66–U+FF9D) + ASCII digits
var matrixChars []rune

func init() {
	for r := rune(0xFF66); r <= 0xFF9D; r++ {
		matrixChars = append(matrixChars, r)
	}
	for r := '0'; r <= '9'; r++ {
		matrixChars = append(matrixChars, r)
	}
}

func randChar() rune {
	return matrixChars[rand.Intn(len(matrixChars))]
}

// colorTier determines the trail gradient for a rain column.
type colorTier int

const (
	tierGreen colorTier = iota
	tierAmber
	tierRed
	tierGrey
)

// agentColorTier maps an agent's health state to a color tier.
func agentColorTier(a server.AgentInfo) colorTier {
	if a.Status != "online" {
		return tierGrey
	}
	if a.CPUPct >= 90 {
		return tierRed
	}
	if a.CPUPct >= 70 || !a.FirewallOn || !a.DiskEncrypted || a.PendingUpdates > 0 {
		return tierAmber
	}
	return tierGreen
}

// sampleTier picks a random agent and returns its color tier.
func sampleTier(agents []server.AgentInfo) colorTier {
	if len(agents) == 0 {
		return tierGreen
	}
	return agentColorTier(agents[rand.Intn(len(agents))])
}

// RainColumn represents a single column of falling characters.
type RainColumn struct {
	head    int       // current row position of the bright head
	speed   int       // rows per tick (1-3)
	trail   int       // trail length (8-20)
	chars   []rune    // character buffer (one per row)
	active  bool      // currently raining
	respawn int       // ticks until respawn (when inactive)
	tier    colorTier // color gradient for this column
}

// NameOverlay is a horizontal agent name displayed over the rain.
type NameOverlay struct {
	text []rune
	row  int
	col  int // starting column
	tier colorTier
	ttl  int // ticks remaining
}

// NameQueue tracks cycling agent names through the rain.
type NameQueue struct {
	index    int // current position in agent list
	ticks    int // ticks since last name injection
	overlays []NameOverlay
}

// initRainColumns creates columns with randomized starting state.
func initRainColumns(width, height int, agents []server.AgentInfo) []RainColumn {
	cols := make([]RainColumn, width)
	for i := range cols {
		tier := sampleTier(agents)
		if rand.Float64() < 0.5 {
			cols[i] = RainColumn{
				head:   rand.Intn(height),
				speed:  1 + rand.Intn(3),
				trail:  8 + rand.Intn(13),
				chars:  makeCharBuf(height),
				active: true,
				tier:   tier,
			}
		} else {
			cols[i] = RainColumn{
				speed:   1 + rand.Intn(3),
				trail:   8 + rand.Intn(13),
				chars:   makeCharBuf(height),
				active:  false,
				respawn: rand.Intn(15),
				tier:    tier,
			}
		}
	}
	return cols
}

func makeCharBuf(height int) []rune {
	buf := make([]rune, height)
	for i := range buf {
		buf[i] = randChar()
	}
	return buf
}

// advanceRain moves all columns forward by one tick and manages name overlays.
func advanceRain(columns []RainColumn, height int, agents []server.AgentInfo, nq *NameQueue) {
	// Tick down existing overlays and advance their row (falling)
	alive := nq.overlays[:0]
	for i := range nq.overlays {
		nq.overlays[i].ttl--
		nq.overlays[i].row++
		if nq.overlays[i].ttl > 0 && nq.overlays[i].row < height {
			alive = append(alive, nq.overlays[i])
		}
	}
	nq.overlays = alive

	// Inject new name overlay every ~50 ticks (~4 seconds)
	nq.ticks++
	if nq.ticks >= 50 && len(agents) > 0 && len(columns) > 20 {
		nq.ticks = 0
		a := agents[nq.index%len(agents)]
		nq.index++
		name := a.Alias
		if name == "" {
			name = a.Hostname
		}
		if name != "" {
			nameRunes := []rune(name)
			maxCol := len(columns) - len(nameRunes) - 4
			if maxCol < 2 {
				maxCol = 2
			}
			col := 2 + rand.Intn(maxCol)
			row := 2 + rand.Intn(height-4)
			if row < 2 {
				row = 2
			}
			nq.overlays = append(nq.overlays, NameOverlay{
				text: nameRunes,
				row:  row,
				col:  col,
				tier: agentColorTier(a),
				ttl:  50, // visible for ~4 seconds
			})
		}
	}

	for i := range columns {
		col := &columns[i]
		if !col.active {
			col.respawn--
			if col.respawn <= 0 {
				col.active = true
				col.head = 0
				col.speed = 1 + rand.Intn(3)
				col.trail = 8 + rand.Intn(13)
				col.tier = sampleTier(agents)
			}
			continue
		}

		col.head += col.speed

		// Mutate ~10% of trail characters
		for row := col.head - col.trail; row < col.head; row++ {
			if row >= 0 && row < height && rand.Float64() < 0.1 {
				col.chars[row] = randChar()
			}
		}

		if col.head-col.trail >= height {
			col.active = false
			col.respawn = rand.Intn(16)
		}
	}
}

// trailStyles returns the 4 gradient styles for a given color tier.
func trailStyles(t colorTier) (head, bright, mid, dim lipgloss.Style) {
	switch t {
	case tierAmber:
		return TrailAmberHead, TrailAmberBright, TrailAmberMid, TrailAmberDim
	case tierRed:
		return TrailRedHead, TrailRedBright, TrailRedMid, TrailRedDim
	case tierGrey:
		return TrailGreyHead, TrailGreyBright, TrailGreyMid, TrailGreyDim
	default:
		return TrailHead, TrailBright, TrailMid, TrailDim
	}
}

// renderScreensaver builds the full-screen rain frame.
func renderScreensaver(columns []RainColumn, width, height int, _ []server.AgentInfo, nq *NameQueue) string {
	if width <= 0 || height <= 0 {
		return ""
	}

	// Build overlay lookup: map[row] -> list of overlays affecting that row
	type overlayHit struct {
		ch   rune
		tier colorTier
	}
	overlayMap := make(map[[2]int]overlayHit) // [row, col] -> character
	for _, ov := range nq.overlays {
		for i, r := range ov.text {
			overlayMap[[2]int{ov.row, ov.col + i}] = overlayHit{r, ov.tier}
		}
	}

	var b strings.Builder
	for row := 0; row < height; row++ {
		for col := 0; col < width; col++ {
			// Check for name overlay at this position
			if hit, ok := overlayMap[[2]int{row, col}]; ok {
				_, sBright, _, _ := trailStyles(hit.tier)
				b.WriteString(sBright.Render(string(hit.ch)))
				continue
			}

			if col >= len(columns) {
				b.WriteRune(' ')
				continue
			}
			c := &columns[col]
			if !c.active && c.head == 0 {
				b.WriteRune(' ')
				continue
			}

			dist := c.head - row
			if dist < 0 || dist >= c.trail || row >= len(c.chars) {
				b.WriteRune(' ')
				continue
			}

			ch := string(c.chars[row])
			sHead, sBright, sMid, sDim := trailStyles(c.tier)
			switch {
			case dist == 0:
				b.WriteString(sHead.Render(ch))
			case dist <= 3:
				b.WriteString(sBright.Render(ch))
			case dist <= c.trail/2:
				b.WriteString(sMid.Render(ch))
			default:
				b.WriteString(sDim.Render(ch))
			}
		}
		if row < height-1 {
			b.WriteRune('\n')
		}
	}

	return b.String()
}
