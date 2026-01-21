package iterm

import (
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/hpanchasara/cm/internal/model"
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

// DiscoverRunningInstances discovers running Claude instances from processes
// Only includes instances that have a TTY (interactive sessions we can jump to)
func DiscoverRunningInstances() ([]model.ClaudeInstance, error) {
	processes, err := GetRunningClaudeProcesses()
	if err != nil || len(processes) == 0 {
		return nil, err
	}

	// Get iTerm sessions for matching
	sessions, _ := GetAllSessions()
	ttyToSession := make(map[string]ITermSession)
	for _, s := range sessions {
		ttyToSession[s.TTY] = s
	}

	var instances []model.ClaudeInstance
	for _, proc := range processes {
		// Skip processes without a TTY (background/detached processes)
		if proc.TTY == "" {
			continue
		}

		// Only include if we can find the matching iTerm session
		session, hasSession := ttyToSession[proc.TTY]
		if !hasSession {
			continue
		}

		instance := model.ClaudeInstance{
			ProjectPath:    proc.WorkingDir,
			ProjectName:    filepath.Base(proc.WorkingDir),
			Running:        true,
			PID:            proc.PID,
			TTY:            proc.TTY,
			LastActivity:   time.Now(),
			ITermWindowID:  session.WindowID,
			ITermTabID:     session.TabID,
			ITermSessionID: session.SessionID,
		}

		// Try to get git branch
		instance.GitBranch = getGitBranch(proc.WorkingDir)

		instances = append(instances, instance)
	}

	return instances, nil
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

// MatchInstancesToITerm matches Claude instances to iTerm sessions
func MatchInstancesToITerm(instances []model.ClaudeInstance) []model.ClaudeInstance {
	// Get running Claude processes
	processes, err := GetRunningClaudeProcesses()
	if err != nil || len(processes) == 0 {
		return instances
	}

	// Get iTerm sessions
	sessions, err := GetAllSessions()
	if err != nil || len(sessions) == 0 {
		return instances
	}

	// Create a map of TTY to iTerm session
	ttyToSession := make(map[string]ITermSession)
	for _, s := range sessions {
		ttyToSession[s.TTY] = s
	}

	// Match instances by working directory
	for i := range instances {
		for _, proc := range processes {
			// Match by working directory (check if paths match or are parent/child)
			if pathsMatch(instances[i].ProjectPath, proc.WorkingDir) {
				// Found a matching process
				instances[i].Running = true
				instances[i].PID = proc.PID
				instances[i].TTY = proc.TTY

				// Link to iTerm session if available
				if proc.TTY != "" {
					if session, ok := ttyToSession[proc.TTY]; ok {
						instances[i].ITermWindowID = session.WindowID
						instances[i].ITermTabID = session.TabID
						instances[i].ITermSessionID = session.SessionID
					}
				}
				break
			}
		}
	}

	return instances
}

// pathsMatch checks if two paths refer to the same directory or are parent/child
func pathsMatch(sessionPath, processPath string) bool {
	if sessionPath == "" || processPath == "" {
		return false
	}

	// Clean both paths
	sessionPath = filepath.Clean(sessionPath)
	processPath = filepath.Clean(processPath)

	// Exact match
	if sessionPath == processPath {
		return true
	}

	// Check if process is in a subdirectory of the session path
	if strings.HasPrefix(processPath, sessionPath+"/") {
		return true
	}

	// Check if session path is in a subdirectory of the process path
	if strings.HasPrefix(sessionPath, processPath+"/") {
		return true
	}

	return false
}

// JumpToInstance focuses the iTerm session for an instance
func JumpToInstance(instance model.ClaudeInstance) error {
	if instance.ITermWindowID == "" || instance.ITermTabID == "" || instance.ITermSessionID == "" {
		return nil
	}
	return FocusSession(instance.ITermWindowID, instance.ITermTabID, instance.ITermSessionID)
}
