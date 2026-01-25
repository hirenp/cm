package cmd

import (
	"fmt"
	"os"
	"sort"

	"github.com/hpanchasara/cm/internal/claude"
	"github.com/hpanchasara/cm/internal/model"
	"github.com/hpanchasara/cm/internal/process"
	"github.com/hpanchasara/cm/internal/state"
	"github.com/hpanchasara/cm/internal/terminal"
	"github.com/hpanchasara/cm/internal/ui"
	"github.com/spf13/cobra"
)

var (
	version    = "0.2.0"
	maxStopped int
)

// activeTerminal holds the detected terminal for the current session
var activeTerminal terminal.Terminal

// rootCmd represents the base command
var rootCmd = &cobra.Command{
	Use:   "cm",
	Short: "Claude Manager - Manage Claude Code instances",
	Long: `CM (Claude Manager) is a CLI dashboard tool for managing
multiple Claude Code instances running in terminal emulators on macOS.

Supported terminals: iTerm2, Ghostty

Run 'cm' to see all instances, their status, and jump to any of them.`,
	Run: func(cmd *cobra.Command, args []string) {
		if err := runDashboard(); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	},
}

// Execute runs the root command
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.Version = version
	rootCmd.Flags().IntVar(&maxStopped, "max-stopped", 25, "Maximum number of stopped instances to display")
}

// runDashboard runs the main TUI dashboard
func runDashboard() error {
	// Detect which terminal we're running in
	activeTerminal = terminal.DetectTerminal()
	if activeTerminal == nil {
		fmt.Println("No supported terminal detected. Please run from iTerm2 or Ghostty.")
		return nil
	}

	// Check if terminal is running
	if !activeTerminal.IsRunning() {
		fmt.Printf("%s is not running.\n", activeTerminal.Name())
		return nil
	}

	// Load function for the TUI
	loadFn := func() ([]model.ClaudeInstance, error) {
		return loadInstances()
	}

	// Jump function for the TUI - uses detected terminal
	jumpFn := func(instance model.ClaudeInstance) error {
		session := terminal.SessionFromInstance(instance)
		return activeTerminal.FocusSession(session)
	}

	// Start function for launching Claude in a new window
	startFn := func(dir string) error {
		return activeTerminal.StartClaudeInNewWindow(dir)
	}

	return ui.RunApp(loadFn, jumpFn, startFn)
}

// loadInstances loads and enriches all Claude instances
func loadInstances() ([]model.ClaudeInstance, error) {
	// Primary source: discover running instances directly from OS processes
	runningInstances, _ := process.DiscoverRunningInstances(activeTerminal)

	// Secondary source: discover sessions from Claude project files (for history)
	sessionInstances, _ := claude.DiscoverSessions()
	sessionInstances = claude.DeduplicateSessions(sessionInstances)

	// Create a map of running instances by project path + branch (index in slice)
	runningByKey := make(map[string]int)
	for i, inst := range runningInstances {
		key := inst.ProjectPath + ":" + inst.GitBranch
		runningByKey[key] = i
	}

	// Merge: running instances take priority, add non-running from sessions
	// Also copy SessionID from session instances to running instances for token matching
	instances := runningInstances

	for _, sessionInst := range sessionInstances {
		key := sessionInst.ProjectPath + ":" + sessionInst.GitBranch
		if idx, exists := runningByKey[key]; exists {
			// Running instance exists - copy SessionID for token matching
			if instances[idx].SessionID == "" && sessionInst.SessionID != "" {
				instances[idx].SessionID = sessionInst.SessionID
			}
		} else {
			// Not currently running, add as stopped
			sessionInst.Running = false
			instances = append(instances, sessionInst)
		}
	}

	// Enrich with token usage information
	claude.EnrichWithTokens(instances)

	// Load previous state and merge (for crash recovery)
	savedState, err := state.Load()
	if err == nil && len(savedState.KnownInstances) > 0 {
		instances = state.MergeInstances(instances, savedState.KnownInstances)
	}

	// Sort: running instances first, then by last activity
	sort.Slice(instances, func(i, j int) bool {
		if instances[i].Running != instances[j].Running {
			return instances[i].Running // Running instances first
		}
		return instances[i].LastActivity.After(instances[j].LastActivity)
	})

	// Limit stopped instances to the configured maximum
	var running, stopped []model.ClaudeInstance
	for _, inst := range instances {
		if inst.Running {
			running = append(running, inst)
		} else {
			// Skip stopped instances where directory no longer exists
			if _, err := os.Stat(inst.ProjectPath); err != nil {
				continue
			}
			stopped = append(stopped, inst)
		}
	}
	if maxStopped > 0 && len(stopped) > maxStopped {
		stopped = stopped[:maxStopped]
	}
	instances = append(running, stopped...)

	// Save current state
	state.UpdateState(instances)

	return instances, nil
}
