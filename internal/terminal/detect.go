package terminal

import (
	"os"
	"os/exec"
	"strconv"
	"strings"
)

// knownTerminals maps process names to terminal identifiers for detection
var knownTerminals = map[string]string{
	"Ghostty":    "Ghostty",
	"ghostty":    "Ghostty",
	"iTerm2":     "iTerm2",
	"iTerm.app":  "iTerm2",
	"iTerm":      "iTerm2",
	"Terminal":   "Terminal.app",
	"Apple_Term": "Terminal.app",
}

// DetectTerminal detects which terminal emulator is being used.
// It first checks the parent process hierarchy, then falls back to
// checking which terminal is running.
func DetectTerminal() Terminal {
	// First try: check parent process chain
	parentName := getParentTerminalName()
	if parentName != "" {
		// Check if parent matches any registered terminal
		for _, newTerm := range registry {
			t := newTerm()
			if matchesTerminal(parentName, t.Name()) {
				return t
			}
		}
	}

	// Fallback: check which registered terminal is running
	for _, newTerm := range registry {
		t := newTerm()
		if t.IsRunning() {
			return t
		}
	}

	return nil // No supported terminal found
}

// matchesTerminal checks if a process name matches a terminal name
func matchesTerminal(processName, terminalName string) bool {
	processLower := strings.ToLower(processName)
	terminalLower := strings.ToLower(terminalName)

	// Direct match
	if processLower == terminalLower {
		return true
	}

	// Check if process name contains terminal name
	if strings.Contains(processLower, terminalLower) {
		return true
	}

	// Check known terminal mappings
	if mapped, ok := knownTerminals[processName]; ok {
		return strings.EqualFold(mapped, terminalName)
	}

	return false
}

// getParentTerminalName walks up the process tree to find a known terminal
func getParentTerminalName() string {
	pid := os.Getpid()

	// Walk up parent chain (max 10 levels to avoid infinite loops)
	for i := 0; i < 10; i++ {
		ppid := getParentPID(pid)
		if ppid <= 1 {
			break
		}

		name := getProcessName(ppid)
		if name == "" {
			break
		}

		// Check if this is a known terminal
		if _, ok := knownTerminals[name]; ok {
			return name
		}

		pid = ppid
	}

	return ""
}

// getParentPID returns the parent PID for a given PID
func getParentPID(pid int) int {
	cmd := exec.Command("ps", "-o", "ppid=", "-p", strconv.Itoa(pid))
	output, err := cmd.Output()
	if err != nil {
		return 0
	}

	ppid, err := strconv.Atoi(strings.TrimSpace(string(output)))
	if err != nil {
		return 0
	}

	return ppid
}

// getProcessName returns the process name for a given PID
func getProcessName(pid int) string {
	cmd := exec.Command("ps", "-o", "comm=", "-p", strconv.Itoa(pid))
	output, err := cmd.Output()
	if err != nil {
		return ""
	}

	name := strings.TrimSpace(string(output))
	// Handle full paths - extract just the binary name
	if idx := strings.LastIndex(name, "/"); idx >= 0 {
		name = name[idx+1:]
	}

	return name
}
