package terminal

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/hpanchasara/cm/internal/iterm"
)

// ITerm implements the Terminal interface for iTerm2
type ITerm struct{}

// NewITerm creates a new iTerm2 terminal instance
func NewITerm() Terminal {
	return &ITerm{}
}

// Name returns the display name of the terminal
func (t *ITerm) Name() string {
	return "iTerm2"
}

// IsRunning checks if iTerm2 is currently running
func (t *ITerm) IsRunning() bool {
	return iterm.IsITermRunning()
}

// DiscoverRunningSessions returns all iTerm2 sessions with TTY information
func (t *ITerm) DiscoverRunningSessions() ([]Session, error) {
	itermSessions, err := iterm.GetAllSessions()
	if err != nil {
		return nil, err
	}

	var sessions []Session
	for _, s := range itermSessions {
		sessions = append(sessions, Session{
			TTY:       s.TTY,
			WindowID:  s.WindowID,
			TabID:     s.TabID,
			SessionID: s.SessionID,
		})
	}

	return sessions, nil
}

// FocusSession focuses a specific iTerm2 session
func (t *ITerm) FocusSession(session Session) error {
	if session.WindowID == "" || session.TabID == "" || session.SessionID == "" {
		// No session info available, just activate iTerm2
		script := `tell application "iTerm2" to activate`
		_, err := iterm.RunAppleScript(script)
		return err
	}

	windowIdx, _ := strconv.Atoi(session.WindowID)
	tabIdx, _ := strconv.Atoi(session.TabID)
	sessionIdx, _ := strconv.Atoi(session.SessionID)

	script := fmt.Sprintf(`
tell application "iTerm2"
	activate
	set w to window %d
	tell w
		set t to tab %d
		tell t
			set s to session %d
			select s
		end tell
		select t
	end tell
	select w
end tell
`, windowIdx, tabIdx, sessionIdx)

	_, err := iterm.RunAppleScript(script)
	return err
}

// StartClaudeInNewWindow opens a new iTerm2 window and starts Claude
func (t *ITerm) StartClaudeInNewWindow(dir string) error {
	// Escape single quotes in the path for shell use
	escapedDir := strings.ReplaceAll(dir, "'", "'\\''")
	script := fmt.Sprintf(`
tell application "iTerm2"
	activate
	create window with default profile
	tell current session of current window
		write text "cd '%s' && claude"
	end tell
end tell
`, escapedDir)

	_, err := iterm.RunAppleScript(script)
	return err
}
