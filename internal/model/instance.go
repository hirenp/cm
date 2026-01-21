package model

import (
	"fmt"
	"time"
)

// ClaudeInstance represents a Claude Code instance
type ClaudeInstance struct {
	SessionID    string    `json:"session_id"`
	ProjectPath  string    `json:"project_path"`
	ProjectName  string    `json:"project_name"`
	GitBranch    string    `json:"git_branch"`
	LastActivity time.Time `json:"last_activity"`
	FirstPrompt  string    `json:"first_prompt"`
	Running      bool      `json:"running"`
	PID          int       `json:"pid,omitempty"`
	TTY          string    `json:"tty,omitempty"`

	// iTerm2 integration
	ITermWindowID  string `json:"iterm_window_id,omitempty"`
	ITermTabID     string `json:"iterm_tab_id,omitempty"`
	ITermSessionID string `json:"iterm_session_id,omitempty"`

	// Todo information
	TodoTotal     int    `json:"todo_total,omitempty"`
	TodoCompleted int    `json:"todo_completed,omitempty"`
	CurrentTask   string `json:"current_task,omitempty"`
}

// HasTodos returns true if the instance has todo items
func (c *ClaudeInstance) HasTodos() bool {
	return c.TodoTotal > 0
}

// TodoProgress returns a string like "3/5" for todo progress
func (c *ClaudeInstance) TodoProgress() string {
	if c.TodoTotal == 0 {
		return "-"
	}
	return fmt.Sprintf("%d/%d", c.TodoCompleted, c.TodoTotal)
}

// ActivityAge returns a human-readable string for how long ago the last activity was
func (c *ClaudeInstance) ActivityAge() string {
	if c.LastActivity.IsZero() {
		return "-"
	}

	d := time.Since(c.LastActivity)

	if d < time.Minute {
		return "just now"
	} else if d < time.Hour {
		mins := int(d.Minutes())
		return fmt.Sprintf("%dm ago", mins)
	} else if d < 24*time.Hour {
		hours := int(d.Hours())
		return fmt.Sprintf("%dh ago", hours)
	}
	days := int(d.Hours() / 24)
	return fmt.Sprintf("%dd ago", days)
}

// ShortProjectName returns a truncated project name for display
func (c *ClaudeInstance) ShortProjectName(maxLen int) string {
	if len(c.ProjectName) <= maxLen {
		return c.ProjectName
	}
	return c.ProjectName[:maxLen-1] + "…"
}

// ShortBranch returns a truncated branch name for display
func (c *ClaudeInstance) ShortBranch(maxLen int) string {
	if len(c.GitBranch) <= maxLen {
		return c.GitBranch
	}
	return c.GitBranch[:maxLen-1] + "…"
}
