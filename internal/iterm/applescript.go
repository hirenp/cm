package iterm

import (
	"bytes"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

// ITermSession represents an iTerm2 session
type ITermSession struct {
	WindowIndex  int
	TabIndex     int
	SessionIndex int
	WindowID     string // For compatibility
	TabID        string // For compatibility
	SessionID    string // For compatibility
	TTY          string
	Name         string
}

// RunAppleScript executes an AppleScript and returns the output
func RunAppleScript(script string) (string, error) {
	cmd := exec.Command("osascript", "-e", script)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("applescript error: %v - %s", err, stderr.String())
	}

	return strings.TrimSpace(stdout.String()), nil
}

// GetAllSessions returns all iTerm2 sessions with their TTYs
func GetAllSessions() ([]ITermSession, error) {
	script := `
tell application "iTerm2"
	set output to ""
	set windowIndex to 0
	repeat with w in windows
		set windowIndex to windowIndex + 1
		set tabIndex to 0
		repeat with t in tabs of w
			set tabIndex to tabIndex + 1
			set sessionIndex to 0
			repeat with s in sessions of t
				set sessionIndex to sessionIndex + 1
				set sessionTTY to tty of s
				set sessionName to name of s
				set output to output & windowIndex & "|" & tabIndex & "|" & sessionIndex & "|" & sessionTTY & "|" & sessionName & linefeed
			end repeat
		end repeat
	end repeat
	return output
end tell
`
	output, err := RunAppleScript(script)
	if err != nil {
		return nil, err
	}

	var sessions []ITermSession
	lines := strings.Split(output, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		parts := strings.SplitN(line, "|", 5)
		if len(parts) < 4 {
			continue
		}

		windowIdx, _ := strconv.Atoi(parts[0])
		tabIdx, _ := strconv.Atoi(parts[1])
		sessionIdx, _ := strconv.Atoi(parts[2])

		session := ITermSession{
			WindowIndex:  windowIdx,
			TabIndex:     tabIdx,
			SessionIndex: sessionIdx,
			WindowID:     parts[0],
			TabID:        parts[1],
			SessionID:    parts[2],
			TTY:          parts[3],
		}
		if len(parts) >= 5 {
			session.Name = parts[4]
		}
		sessions = append(sessions, session)
	}

	return sessions, nil
}

// FocusSession focuses a specific iTerm2 session by index
func FocusSession(windowID, tabID, sessionID string) error {
	windowIdx, _ := strconv.Atoi(windowID)
	tabIdx, _ := strconv.Atoi(tabID)
	sessionIdx, _ := strconv.Atoi(sessionID)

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

	_, err := RunAppleScript(script)
	return err
}

// IsITermRunning checks if iTerm2 is running
func IsITermRunning() bool {
	script := `
tell application "System Events"
	return (name of processes) contains "iTerm2"
end tell
`
	output, err := RunAppleScript(script)
	if err != nil {
		return false
	}
	return strings.ToLower(output) == "true"
}

// StartClaudeInNewWindow opens a new iTerm window and starts Claude in the given directory
func StartClaudeInNewWindow(dir string) error {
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

	_, err := RunAppleScript(script)
	return err
}
