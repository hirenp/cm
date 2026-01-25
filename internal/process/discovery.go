package process

import (
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/hpanchasara/cm/internal/model"
	"github.com/hpanchasara/cm/internal/terminal"
)

// ClaudeProcess represents a running Claude process
type ClaudeProcess struct {
	PID        int
	TTY        string
	WorkingDir string
}

// GetRunningClaudeProcesses finds all running Claude processes
func GetRunningClaudeProcesses() ([]ClaudeProcess, error) {
	// Find Claude processes - match the actual claude binary
	cmd := exec.Command("pgrep", "-x", "claude")
	output, err := cmd.Output()
	if err != nil {
		// pgrep returns error if no processes found
		return nil, nil
	}

	var processes []ClaudeProcess
	pidStrs := strings.Split(strings.TrimSpace(string(output)), "\n")

	for _, pidStr := range pidStrs {
		pid, err := strconv.Atoi(strings.TrimSpace(pidStr))
		if err != nil {
			continue
		}

		// Get working directory for this PID
		workDir := getWorkingDirForPID(pid)
		if workDir == "" {
			continue
		}

		// Get TTY for this PID (may be empty for background processes)
		tty := getTTYForPID(pid)

		processes = append(processes, ClaudeProcess{
			PID:        pid,
			TTY:        tty,
			WorkingDir: workDir,
		})
	}

	return processes, nil
}

// getTTYForPID returns the TTY for a given PID
func getTTYForPID(pid int) string {
	cmd := exec.Command("ps", "-p", strconv.Itoa(pid), "-o", "tty=")
	output, err := cmd.Output()
	if err != nil {
		return ""
	}

	tty := strings.TrimSpace(string(output))
	if tty == "??" || tty == "" {
		return ""
	}

	// Normalize TTY format (e.g., "ttys001" -> "/dev/ttys001")
	if !strings.HasPrefix(tty, "/dev/") {
		tty = "/dev/" + tty
	}

	return tty
}

// getWorkingDirForPID returns the working directory for a given PID using lsof
func getWorkingDirForPID(pid int) string {
	cmd := exec.Command("lsof", "-p", strconv.Itoa(pid))
	output, err := cmd.Output()
	if err != nil {
		return ""
	}

	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		if strings.Contains(line, "cwd") {
			fields := strings.Fields(line)
			if len(fields) > 0 {
				// The path is the last field
				return fields[len(fields)-1]
			}
		}
	}

	return ""
}

// getGitBranch returns the current git branch for a directory
func getGitBranch(dir string) string {
	cmd := exec.Command("git", "-C", dir, "rev-parse", "--abbrev-ref", "HEAD")
	output, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(output))
}

// DiscoverRunningInstances discovers running Claude instances from processes
// and optionally matches them to terminal sessions
func DiscoverRunningInstances(term terminal.Terminal) ([]model.ClaudeInstance, error) {
	processes, err := GetRunningClaudeProcesses()
	if err != nil || len(processes) == 0 {
		return nil, err
	}

	// Get terminal sessions for matching (if supported)
	var ttyToSession map[string]terminal.Session
	if term != nil {
		sessions, _ := term.DiscoverRunningSessions()
		if len(sessions) > 0 {
			ttyToSession = make(map[string]terminal.Session)
			for _, s := range sessions {
				ttyToSession[s.TTY] = s
			}
		}
	}

	var instances []model.ClaudeInstance
	for _, proc := range processes {
		// Skip processes without a TTY (background/detached processes)
		if proc.TTY == "" {
			continue
		}

		instance := model.ClaudeInstance{
			ProjectPath:  proc.WorkingDir,
			ProjectName:  filepath.Base(proc.WorkingDir),
			Running:      true,
			PID:          proc.PID,
			TTY:          proc.TTY,
			LastActivity: time.Now(),
		}

		// Link to terminal session if available
		if ttyToSession != nil {
			if session, ok := ttyToSession[proc.TTY]; ok {
				instance.ITermWindowID = session.WindowID
				instance.ITermTabID = session.TabID
				instance.ITermSessionID = session.SessionID
			}
		}

		// Try to get git branch
		instance.GitBranch = getGitBranch(proc.WorkingDir)

		instances = append(instances, instance)
	}

	return instances, nil
}
