package terminal

import (
	"fmt"
	"strings"

	"github.com/hpanchasara/cm/internal/iterm"
)

// Ghostty implements the Terminal interface for Ghostty terminal
type Ghostty struct{}

// NewGhostty creates a new Ghostty terminal instance
func NewGhostty() Terminal {
	return &Ghostty{}
}

// Name returns the display name of the terminal
func (t *Ghostty) Name() string {
	return "Ghostty"
}

// IsRunning checks if Ghostty is currently running
func (t *Ghostty) IsRunning() bool {
	script := `tell application "System Events" to return (name of processes) contains "Ghostty"`
	output, err := iterm.RunAppleScript(script)
	if err != nil {
		return false
	}
	return strings.ToLower(output) == "true"
}

// DiscoverRunningSessions returns terminal sessions with TTY info.
// Ghostty doesn't expose session/TTY information via AppleScript,
// so we return nil. Running Claude processes will still be discovered
// via process detection but can't be matched to specific Ghostty windows.
func (t *Ghostty) DiscoverRunningSessions() ([]Session, error) {
	return nil, nil
}

// FocusSession brings Ghostty to the foreground.
// Ghostty doesn't support focusing specific tabs/windows via AppleScript,
// so we just activate the application.
func (t *Ghostty) FocusSession(session Session) error {
	script := `tell application "Ghostty" to activate`
	_, err := iterm.RunAppleScript(script)
	return err
}

// StartClaudeInNewWindow opens a new Ghostty window and starts Claude.
// Uses keystroke simulation since Ghostty doesn't have native AppleScript support.
func (t *Ghostty) StartClaudeInNewWindow(dir string) error {
	// Escape special characters for AppleScript and shell
	escapedDir := escapeForAppleScript(dir)

	// The command to type in the new window
	command := fmt.Sprintf("cd '%s' && claude", strings.ReplaceAll(dir, "'", "'\\''"))
	escapedCommand := escapeForAppleScript(command)

	script := fmt.Sprintf(`
tell application "Ghostty" to activate
delay 0.3
tell application "System Events"
	tell process "Ghostty"
		keystroke "n" using command down
		delay 0.5
		keystroke "%s"
		keystroke return
	end tell
end tell
`, escapedCommand)

	_, err := iterm.RunAppleScript(script)
	if err != nil {
		// If keystroke approach fails, try alternative: activate and let user type
		fallbackScript := `tell application "Ghostty" to activate`
		iterm.RunAppleScript(fallbackScript)
		return fmt.Errorf("opened Ghostty but couldn't send command: %w (please manually cd to %s and run claude)", err, escapedDir)
	}

	return nil
}

// escapeForAppleScript escapes special characters for use in AppleScript strings
func escapeForAppleScript(s string) string {
	// Escape backslashes first, then quotes
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "\"", "\\\"")
	return s
}
