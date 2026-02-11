package tui

import (
	"sort"
	"time"

	"github.com/betaflag/ronin/internal/server"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type viewState int

const (
	viewSplash viewState = iota
	viewDashboard
	viewDetail
	viewScreensaver
	viewHacking
)

type tickMsg time.Time

type agentUpdateMsg []server.AgentInfo

type eventUpdateMsg []server.Event

type animTickMsg struct{}

type shellReadyMsg struct {
	Port int
	Err  error
}

type ServerActions struct {
	Dismiss    func(id string)
	Rename     func(id, name string)
	PushUpdate func(id string)
	OpenShell  func(string) (int, error)
}

type Model struct {
	agents          []server.AgentInfo
	updates         <-chan []server.AgentInfo
	events          []server.Event
	eventsCh        <-chan []server.Event
	actions         ServerActions
	cursor          int
	width           int
	height          int
	view            viewState
	selectedAgentID string
	clockTime       time.Time
	confirmQuit     bool
	idleTicks       int
	rainColumns     []RainColumn
	nameQueue       NameQueue
	prevView        viewState
	renaming        bool
	renameInput     textinput.Model
	renameAgentID   string
	hackingPhase    int
	bootPhase       int
	shellPort       int
	shellErr        error
	shellAgentID    string
	serverAddr      string
	version         string
}

func NewModel(updates <-chan []server.AgentInfo, events <-chan []server.Event, actions ServerActions, serverAddr, version string) Model {
	return Model{
		updates:    updates,
		eventsCh:   events,
		actions:    actions,
		view:       viewSplash,
		clockTime:  time.Now(),
		serverAddr: serverAddr,
		version:    version,
	}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(
		tickCmd(),
		pollUpdates(m.updates),
		pollEvents(m.eventsCh),
		animTickCmd(), // drives boot animation
	)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		// Handle rename input mode first
		if m.renaming {
			switch msg.Type {
			case tea.KeyEnter:
				name := m.renameInput.Value()
				if m.actions.Rename != nil {
					m.actions.Rename(m.renameAgentID, name)
				}
				m.renaming = false
				return m, nil
			case tea.KeyEsc:
				m.renaming = false
				return m, nil
			default:
				var cmd tea.Cmd
				m.renameInput, cmd = m.renameInput.Update(msg)
				return m, cmd
			}
		}

		// Handle quit confirmation
		if m.confirmQuit {
			switch msg.String() {
			case "y", "q":
				return m, tea.Quit
			default:
				m.confirmQuit = false
				return m, nil
			}
		}

		switch m.view {
		case viewSplash:
			// Any key skips splash
			m.view = viewDashboard
			return m, nil
		case viewScreensaver:
			// Any key dismisses screensaver
			m.view = m.prevView
			m.idleTicks = 0
			return m, nil
		case viewDashboard:
			m.idleTicks = 0
			switch msg.String() {
			case "q", "ctrl+c":
				m.confirmQuit = true
				return m, nil
			case "m":
				m.prevView = viewDashboard
				m.rainColumns = initRainColumns(m.width, m.height, m.agents)
				m.nameQueue = NameQueue{}
				m.view = viewScreensaver
				return m, animTickCmd()
			case "j", "down":
				if len(m.agents) > 0 {
					m.cursor = (m.cursor + 1) % len(m.agents)
				}
			case "k", "up":
				if len(m.agents) > 0 {
					m.cursor = (m.cursor - 1 + len(m.agents)) % len(m.agents)
				}
			case "enter":
				if len(m.agents) > 0 {
					sorted := m.sortedAgents()
					if m.cursor < len(sorted) {
						m.selectedAgentID = sorted[m.cursor].ID
						m.view = viewDetail
					}
				}
			case "r":
				if len(m.agents) > 0 {
					sorted := m.sortedAgents()
					if m.cursor < len(sorted) {
						agent := sorted[m.cursor]
						m.renameAgentID = agent.ID
						ti := textinput.New()
						currentName := agent.Hostname
						if agent.Alias != "" {
							currentName = agent.Alias
						}
						ti.SetValue(currentName)
						ti.Focus()
						ti.CharLimit = 40
						m.renameInput = ti
						m.renaming = true
						return m, ti.Cursor.BlinkCmd()
					}
				}
			case "d":
				if len(m.agents) > 0 && m.actions.Dismiss != nil {
					sorted := m.sortedAgents()
					if m.cursor < len(sorted) && sorted[m.cursor].Status == "offline" {
						m.actions.Dismiss(sorted[m.cursor].ID)
					}
				}
			case "s":
				if m.actions.OpenShell != nil && len(m.agents) > 0 {
					sorted := m.sortedAgents()
					if m.cursor < len(sorted) && sorted[m.cursor].Status == "online" {
						agentID := sorted[m.cursor].ID
						m.selectedAgentID = agentID
						m.shellAgentID = agentID
						m.hackingPhase = 0
						m.shellPort = 0
						m.shellErr = nil
						m.view = viewHacking
						return m, tea.Batch(animTickCmd(), openShellCmd(m.actions.OpenShell, agentID))
					}
				}
			}
		case viewDetail:
			m.idleTicks = 0
			switch msg.String() {
			case "q", "ctrl+c":
				m.confirmQuit = true
				return m, nil
			case "m":
				m.prevView = viewDetail
				m.rainColumns = initRainColumns(m.width, m.height, m.agents)
				m.nameQueue = NameQueue{}
				m.view = viewScreensaver
				return m, animTickCmd()
			case "esc":
				m.view = viewDashboard
			case "u":
				if m.actions.PushUpdate != nil {
					for _, a := range m.agents {
						if a.ID == m.selectedAgentID && a.Status == "online" {
							m.actions.PushUpdate(a.ID)
							break
						}
					}
				}
			case "s":
				if m.actions.OpenShell != nil && m.selectedAgentID != "" {
					m.shellAgentID = m.selectedAgentID
					m.hackingPhase = 0
					m.shellPort = 0
					m.shellErr = nil
					m.view = viewHacking
					return m, tea.Batch(animTickCmd(), openShellCmd(m.actions.OpenShell, m.selectedAgentID))
				}
			}
		case viewHacking:
			switch msg.String() {
			case "esc":
				m.view = viewDetail
				return m, nil
			case "q", "ctrl+c":
				m.confirmQuit = true
				return m, nil
			}
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case tickMsg:
		m.clockTime = time.Now()
		if m.view == viewDashboard || m.view == viewDetail {
			m.idleTicks++
			if m.idleTicks >= 120 {
				m.prevView = m.view
				m.rainColumns = initRainColumns(m.width, m.height, m.agents)
				m.nameQueue = NameQueue{}
				m.view = viewScreensaver
				m.idleTicks = 0
				return m, tea.Batch(tickCmd(), animTickCmd())
			}
		}
		return m, tickCmd()

	case animTickMsg:
		if m.view == viewSplash {
			if m.bootPhase < bootPhaseDone {
				m.bootPhase++
			}
			if m.bootPhase >= bootPhaseDone {
				m.view = viewDashboard
				return m, nil
			}
			return m, animTickCmd()
		}
		if m.view == viewScreensaver {
			advanceRain(m.rainColumns, m.height, m.agents, &m.nameQueue)
			return m, animTickCmd()
		}
		if m.view == viewHacking {
			if m.hackingPhase < hackPhaseDone {
				m.hackingPhase++
			}
			if m.hackingPhase < hackPhaseDone {
				return m, animTickCmd()
			}
			return m, nil
		}
		return m, nil

	case shellReadyMsg:
		m.shellPort = msg.Port
		m.shellErr = msg.Err
		return m, nil

	case agentUpdateMsg:
		m.agents = msg
		if m.cursor >= len(m.agents) && len(m.agents) > 0 {
			m.cursor = len(m.agents) - 1
		}
		return m, pollUpdates(m.updates)

	case eventUpdateMsg:
		m.events = msg
		return m, pollEvents(m.eventsCh)
	}

	return m, nil
}

func (m Model) View() string {
	switch m.view {
	case viewSplash:
		return renderSplash(m.width, m.height, m.bootPhase)
	case viewScreensaver:
		return renderScreensaver(m.rainColumns, m.width, m.height, m.agents, &m.nameQueue)
	case viewHacking:
		return renderHacking(m.hackingPhase, m.shellPort, m.shellErr, m.width, m.height)
	case viewDetail:
		for _, a := range m.agents {
			if a.ID == m.selectedAgentID {
				return renderDetail(a, m.width, m.height, m.clockTime, m.confirmQuit)
			}
		}
		return renderDashboard(m.agents, m.cursor, m.width, m.height, m.clockTime, m.events, m.confirmQuit, m.renameFooter(), m.serverAddr, m.version)
	default:
		return renderDashboard(m.agents, m.cursor, m.width, m.height, m.clockTime, m.events, m.confirmQuit, m.renameFooter(), m.serverAddr, m.version)
	}
}

func (m Model) renameFooter() string {
	if !m.renaming {
		return ""
	}
	return HeaderRow.Render("  Rename: ") + m.renameInput.View() + "  " + footerBar("Enter", "OK", "Esc", "Cancel")
}

func (m Model) sortedAgents() []server.AgentInfo {
	sorted := make([]server.AgentInfo, len(m.agents))
	copy(sorted, m.agents)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].Status != sorted[j].Status {
			return sorted[i].Status == "online"
		}
		ni := sorted[i].Alias
		if ni == "" {
			ni = sorted[i].Hostname
		}
		nj := sorted[j].Alias
		if nj == "" {
			nj = sorted[j].Hostname
		}
		return ni < nj
	})
	return sorted
}

func tickCmd() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func pollUpdates(ch <-chan []server.AgentInfo) tea.Cmd {
	return func() tea.Msg {
		agents := <-ch
		return agentUpdateMsg(agents)
	}
}

func pollEvents(ch <-chan []server.Event) tea.Cmd {
	return func() tea.Msg {
		events := <-ch
		return eventUpdateMsg(events)
	}
}

func animTickCmd() tea.Cmd {
	return tea.Tick(80*time.Millisecond, func(t time.Time) tea.Msg {
		return animTickMsg{}
	})
}

func openShellCmd(openShell func(string) (int, error), agentID string) tea.Cmd {
	return func() tea.Msg {
		port, err := openShell(agentID)
		return shellReadyMsg{Port: port, Err: err}
	}
}
