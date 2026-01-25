package terminal

import "github.com/hpanchasara/cm/internal/model"

// Terminal defines the interface for terminal emulator integrations.
// Implementing this interface allows cm to work with different terminals.
type Terminal interface {
	// Name returns the display name of the terminal (e.g., "Ghostty", "iTerm2")
	Name() string

	// IsRunning checks if the terminal application is currently running
	IsRunning() bool

	// DiscoverRunningSessions returns terminal sessions with TTY information.
	// This allows matching running Claude processes to specific terminal windows/tabs.
	// Returns nil if the terminal doesn't support session enumeration.
	DiscoverRunningSessions() ([]Session, error)

	// FocusSession brings a specific session to the foreground.
	// Some terminals may only support bringing the app to focus without
	// targeting a specific session.
	FocusSession(session Session) error

	// StartClaudeInNewWindow opens a new terminal window and starts Claude
	// in the specified directory.
	StartClaudeInNewWindow(dir string) error
}

// Session represents a terminal session that can be matched to a Claude process
type Session struct {
	TTY       string // TTY device path (e.g., /dev/ttys001)
	WindowID  string // Terminal-specific window identifier
	TabID     string // Terminal-specific tab identifier
	SessionID string // Terminal-specific session identifier
}

// SessionFromInstance extracts terminal session info from a ClaudeInstance
func SessionFromInstance(inst model.ClaudeInstance) Session {
	return Session{
		TTY:       inst.TTY,
		WindowID:  inst.ITermWindowID,
		TabID:     inst.ITermTabID,
		SessionID: inst.ITermSessionID,
	}
}

// registry holds constructors for all supported terminals
var registry = []func() Terminal{
	NewITerm,
	NewGhostty,
}

// GetRegisteredTerminals returns instances of all registered terminals
func GetRegisteredTerminals() []Terminal {
	var terminals []Terminal
	for _, newTerm := range registry {
		terminals = append(terminals, newTerm())
	}
	return terminals
}
