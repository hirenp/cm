package ui

import (
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/hirenp/cm/internal/model"
)

// KeyMap defines the keybindings for the TUI
type KeyMap struct {
	Up      key.Binding
	Down    key.Binding
	Enter   key.Binding
	Refresh key.Binding
	Quit    key.Binding
	Help    key.Binding
	Start   key.Binding
	Filter  key.Binding
	Escape  key.Binding
	Toggle  key.Binding
}

// DefaultKeyMap returns the default keybindings
func DefaultKeyMap() KeyMap {
	return KeyMap{
		Up: key.NewBinding(
			key.WithKeys("up", "k"),
			key.WithHelp("↑/k", "up"),
		),
		Down: key.NewBinding(
			key.WithKeys("down", "j"),
			key.WithHelp("↓/j", "down"),
		),
		Enter: key.NewBinding(
			key.WithKeys("enter"),
			key.WithHelp("enter", "jump to instance"),
		),
		Refresh: key.NewBinding(
			key.WithKeys("r"),
			key.WithHelp("r", "refresh"),
		),
		Quit: key.NewBinding(
			key.WithKeys("q", "ctrl+c"),
			key.WithHelp("q", "quit"),
		),
		Help: key.NewBinding(
			key.WithKeys("?"),
			key.WithHelp("?", "help"),
		),
		Start: key.NewBinding(
			key.WithKeys("s"),
			key.WithHelp("s", "start stopped project"),
		),
		Filter: key.NewBinding(
			key.WithKeys("/"),
			key.WithHelp("/", "filter"),
		),
		Escape: key.NewBinding(
			key.WithKeys("esc"),
			key.WithHelp("esc", "clear filter"),
		),
		Toggle: key.NewBinding(
			key.WithKeys("t"),
			key.WithHelp("t", "toggle cost/tokens"),
		),
	}
}

// Model represents the TUI state
type Model struct {
	instances     []model.ClaudeInstance
	cursor        int
	width         int
	height        int
	keys          KeyMap
	showHelp      bool
	showTokens    bool // false = show cost (default), true = show tokens
	err           error
	jumping       bool
	jumpToWindow  func(instance model.ClaudeInstance) error
	startProject  func(dir string) error
	filtering     bool
	filterText    string
	statusMessage string
}

// NewModel creates a new TUI model
func NewModel(instances []model.ClaudeInstance, jumpFn func(model.ClaudeInstance) error) Model {
	return Model{
		instances:    instances,
		cursor:       0,
		keys:         DefaultKeyMap(),
		jumpToWindow: jumpFn,
	}
}

// SetStartProjectFn sets the function to start a project in a new window
func (m *Model) SetStartProjectFn(fn func(dir string) error) {
	m.startProject = fn
}

// FilteredInstances returns instances matching the current filter
func (m Model) FilteredInstances() []model.ClaudeInstance {
	if m.filterText == "" {
		return m.instances
	}

	filter := strings.ToLower(m.filterText)
	var filtered []model.ClaudeInstance
	for _, inst := range m.instances {
		projectMatch := strings.Contains(strings.ToLower(inst.ProjectName), filter)
		branchMatch := strings.Contains(strings.ToLower(inst.GitBranch), filter)
		if projectMatch || branchMatch {
			filtered = append(filtered, inst)
		}
	}
	return filtered
}

// IsFiltering returns whether filter mode is active
func (m Model) IsFiltering() bool {
	return m.filtering
}

// FilterText returns the current filter text
func (m Model) FilterText() string {
	return m.filterText
}

// StatusMessage returns the current status message
func (m Model) StatusMessage() string {
	return m.statusMessage
}

// SetInstances updates the instances list
func (m *Model) SetInstances(instances []model.ClaudeInstance) {
	m.instances = instances
	if m.cursor >= len(instances) && len(instances) > 0 {
		m.cursor = len(instances) - 1
	}
}

// Init implements tea.Model
func (m Model) Init() tea.Cmd {
	return nil
}

// Update implements tea.Model
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		// Handle filter mode input
		if m.filtering {
			switch msg.Type {
			case tea.KeyEsc:
				m.filtering = false
				m.filterText = ""
				m.cursor = 0
				return m, nil
			case tea.KeyEnter:
				m.filtering = false
				return m, nil
			case tea.KeyBackspace:
				if len(m.filterText) > 0 {
					m.filterText = m.filterText[:len(m.filterText)-1]
					m.cursor = 0
				}
				return m, nil
			case tea.KeyRunes:
				m.filterText += string(msg.Runes)
				m.cursor = 0
				return m, nil
			}
			return m, nil
		}

		// Normal mode keybindings
		switch {
		case key.Matches(msg, m.keys.Quit):
			return m, tea.Quit

		case key.Matches(msg, m.keys.Up):
			filtered := m.FilteredInstances()
			if m.cursor > 0 {
				m.cursor--
			} else if len(filtered) > 0 {
				m.cursor = 0
			}

		case key.Matches(msg, m.keys.Down):
			filtered := m.FilteredInstances()
			if m.cursor < len(filtered)-1 {
				m.cursor++
			}

		case key.Matches(msg, m.keys.Refresh):
			m.statusMessage = ""
			return m, refreshCmd()

		case key.Matches(msg, m.keys.Enter):
			filtered := m.FilteredInstances()
			if len(filtered) > 0 && m.jumpToWindow != nil && m.cursor < len(filtered) {
				instance := filtered[m.cursor]
				if instance.Running {
					m.jumping = true
					return m, jumpCmd(m.jumpToWindow, instance)
				}
			}

		case key.Matches(msg, m.keys.Start):
			filtered := m.FilteredInstances()
			if len(filtered) > 0 && m.startProject != nil && m.cursor < len(filtered) {
				instance := filtered[m.cursor]
				if !instance.Running {
					return m, startCmd(m.startProject, instance.ProjectPath)
				} else {
					m.statusMessage = "Instance is already running"
				}
			}

		case key.Matches(msg, m.keys.Filter):
			m.filtering = true
			m.filterText = ""
			return m, nil

		case key.Matches(msg, m.keys.Escape):
			if m.filterText != "" {
				m.filterText = ""
				m.cursor = 0
			}

		case key.Matches(msg, m.keys.Help):
			m.showHelp = !m.showHelp

		case key.Matches(msg, m.keys.Toggle):
			m.showTokens = !m.showTokens
		}

	case refreshMsg:
		// This will be handled by the app to reload instances
		return m, nil

	case jumpCompleteMsg:
		m.jumping = false
		if msg.err != nil {
			m.err = msg.err
		}
		return m, nil

	case startCompleteMsg:
		if msg.err != nil {
			m.err = msg.err
		} else {
			m.statusMessage = "Started Claude in new window"
		}
		return m, nil

	case instancesMsg:
		m.instances = msg.instances
		filtered := m.FilteredInstances()
		if m.cursor >= len(filtered) && len(filtered) > 0 {
			m.cursor = len(filtered) - 1
		}
	}

	return m, nil
}

// SelectedInstance returns the currently selected instance
func (m Model) SelectedInstance() *model.ClaudeInstance {
	filtered := m.FilteredInstances()
	if len(filtered) == 0 || m.cursor >= len(filtered) {
		return nil
	}
	return &filtered[m.cursor]
}

// Messages
type refreshMsg struct{}
type jumpCompleteMsg struct{ err error }
type startCompleteMsg struct{ err error }
type instancesMsg struct{ instances []model.ClaudeInstance }

// Commands
func refreshCmd() tea.Cmd {
	return func() tea.Msg {
		return refreshMsg{}
	}
}

func jumpCmd(jumpFn func(model.ClaudeInstance) error, instance model.ClaudeInstance) tea.Cmd {
	return func() tea.Msg {
		err := jumpFn(instance)
		return jumpCompleteMsg{err: err}
	}
}

func startCmd(startFn func(dir string) error, dir string) tea.Cmd {
	return func() tea.Msg {
		err := startFn(dir)
		return startCompleteMsg{err: err}
	}
}

// NewInstancesMsg creates a message to update instances
func NewInstancesMsg(instances []model.ClaudeInstance) tea.Msg {
	return instancesMsg{instances: instances}
}
