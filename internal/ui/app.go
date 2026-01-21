package ui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/hpanchasara/cm/internal/model"
)

// App represents the main application
type App struct {
	model        Model
	loadFn       func() ([]model.ClaudeInstance, error)
	refreshAfter bool
}

// NewApp creates a new application
func NewApp(loadFn func() ([]model.ClaudeInstance, error), jumpFn func(model.ClaudeInstance) error) *App {
	return &App{
		model:  NewModel(nil, jumpFn),
		loadFn: loadFn,
	}
}

// Run starts the TUI application
func (a *App) Run() error {
	// Initial load
	instances, err := a.loadFn()
	if err != nil {
		return err
	}
	a.model.SetInstances(instances)

	p := tea.NewProgram(a.model, tea.WithAltScreen())
	_, err = p.Run()
	return err
}

// AppModel wraps the Model to handle refresh
type AppModel struct {
	Model
	loadFn func() ([]model.ClaudeInstance, error)
}

// NewAppModel creates a new app model with refresh capability
func NewAppModel(loadFn func() ([]model.ClaudeInstance, error), jumpFn func(model.ClaudeInstance) error, startFn func(dir string) error) AppModel {
	m := NewModel(nil, jumpFn)
	m.SetStartProjectFn(startFn)
	return AppModel{
		Model:  m,
		loadFn: loadFn,
	}
}

// Init implements tea.Model with initial load
func (m AppModel) Init() tea.Cmd {
	return m.loadCmd()
}

// Update implements tea.Model with refresh handling
func (m AppModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case refreshMsg:
		return m, m.loadCmd()

	case instancesMsg:
		m.instances = msg.instances
		if m.cursor >= len(m.instances) && len(m.instances) > 0 {
			m.cursor = len(m.instances) - 1
		}
		return m, nil
	}

	// Delegate to base model
	newModel, cmd := m.Model.Update(msg)
	m.Model = newModel.(Model)
	return m, cmd
}

// loadCmd creates a command to load instances
func (m AppModel) loadCmd() tea.Cmd {
	return func() tea.Msg {
		instances, err := m.loadFn()
		if err != nil {
			return instancesMsg{instances: nil}
		}
		return instancesMsg{instances: instances}
	}
}

// RunApp starts the TUI with the given functions
func RunApp(loadFn func() ([]model.ClaudeInstance, error), jumpFn func(model.ClaudeInstance) error, startFn func(dir string) error) error {
	model := NewAppModel(loadFn, jumpFn, startFn)
	p := tea.NewProgram(model, tea.WithAltScreen())
	_, err := p.Run()
	return err
}
