package ui

import (
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/hpanchasara/cm/internal/model"
)

// KeyMap defines the keybindings for the TUI
type KeyMap struct {
	Up      key.Binding
	Down    key.Binding
	Enter   key.Binding
	Refresh key.Binding
	Quit    key.Binding
	Help    key.Binding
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
	}
}

// Model represents the TUI state
type Model struct {
	instances    []model.ClaudeInstance
	cursor       int
	width        int
	height       int
	keys         KeyMap
	showHelp     bool
	err          error
	jumping      bool
	jumpToWindow func(instance model.ClaudeInstance) error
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
		switch {
		case key.Matches(msg, m.keys.Quit):
			return m, tea.Quit

		case key.Matches(msg, m.keys.Up):
			if m.cursor > 0 {
				m.cursor--
			}

		case key.Matches(msg, m.keys.Down):
			if m.cursor < len(m.instances)-1 {
				m.cursor++
			}

		case key.Matches(msg, m.keys.Refresh):
			return m, refreshCmd()

		case key.Matches(msg, m.keys.Enter):
			if len(m.instances) > 0 && m.jumpToWindow != nil {
				instance := m.instances[m.cursor]
				if instance.Running {
					m.jumping = true
					return m, jumpCmd(m.jumpToWindow, instance)
				}
			}

		case key.Matches(msg, m.keys.Help):
			m.showHelp = !m.showHelp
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

	case instancesMsg:
		m.instances = msg.instances
		if m.cursor >= len(m.instances) && len(m.instances) > 0 {
			m.cursor = len(m.instances) - 1
		}
	}

	return m, nil
}

// SelectedInstance returns the currently selected instance
func (m Model) SelectedInstance() *model.ClaudeInstance {
	if len(m.instances) == 0 || m.cursor >= len(m.instances) {
		return nil
	}
	return &m.instances[m.cursor]
}

// Messages
type refreshMsg struct{}
type jumpCompleteMsg struct{ err error }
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

// NewInstancesMsg creates a message to update instances
func NewInstancesMsg(instances []model.ClaudeInstance) tea.Msg {
	return instancesMsg{instances: instances}
}
