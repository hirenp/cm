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

	// Token usage
	OutputTokens int `json:"output_tokens,omitempty"`
}

// TokenDisplay returns a human-readable string for token count (e.g., "12.5k", "1.2M")
func (c *ClaudeInstance) TokenDisplay() string {
	if c.OutputTokens == 0 {
		return "-"
	}
	if c.OutputTokens >= 1_000_000 {
		return fmt.Sprintf("%.1fM", float64(c.OutputTokens)/1_000_000)
	}
	if c.OutputTokens >= 1_000 {
		return fmt.Sprintf("%.1fk", float64(c.OutputTokens)/1_000)
	}
	return fmt.Sprintf("%d", c.OutputTokens)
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
