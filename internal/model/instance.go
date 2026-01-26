package model

import (
	"fmt"
	"strings"
	"time"
)

// Model pricing per 1M tokens
// Source: https://www.anthropic.com/pricing
type ModelPricing struct {
	InputPer1M       float64
	OutputPer1M      float64
	CacheWritePer1M  float64
	CacheReadPer1M   float64
}

// Pricing table for Claude models
var modelPricing = map[string]ModelPricing{
	"opus": {
		InputPer1M:      15.00,
		OutputPer1M:     75.00,
		CacheWritePer1M: 3.75,
		CacheReadPer1M:  1.50,
	},
	"sonnet": {
		InputPer1M:      3.00,
		OutputPer1M:     15.00,
		CacheWritePer1M: 0.75,
		CacheReadPer1M:  0.30,
	},
	"haiku": {
		InputPer1M:      0.80,
		OutputPer1M:     4.00,
		CacheWritePer1M: 0.20,
		CacheReadPer1M:  0.08,
	},
}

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

	// Token usage (detailed)
	InputTokens        int    `json:"input_tokens,omitempty"`
	OutputTokens       int    `json:"output_tokens,omitempty"`
	CacheCreationTokens int   `json:"cache_creation_tokens,omitempty"`
	CacheReadTokens    int    `json:"cache_read_tokens,omitempty"`
	Model              string `json:"model,omitempty"`
}

// getModelTier extracts the model tier (opus, sonnet, haiku) from the full model name
func getModelTier(model string) string {
	model = strings.ToLower(model)
	if strings.Contains(model, "opus") {
		return "opus"
	}
	if strings.Contains(model, "haiku") {
		return "haiku"
	}
	// Default to sonnet (most common)
	return "sonnet"
}

// CalculateCost returns the estimated cost in dollars based on token usage and model
func (c *ClaudeInstance) CalculateCost() float64 {
	tier := getModelTier(c.Model)
	pricing, ok := modelPricing[tier]
	if !ok {
		pricing = modelPricing["sonnet"] // Default to sonnet pricing
	}

	// Calculate cost for each token type (price is per 1M tokens)
	inputCost := float64(c.InputTokens) / 1_000_000 * pricing.InputPer1M
	outputCost := float64(c.OutputTokens) / 1_000_000 * pricing.OutputPer1M
	cacheWriteCost := float64(c.CacheCreationTokens) / 1_000_000 * pricing.CacheWritePer1M
	cacheReadCost := float64(c.CacheReadTokens) / 1_000_000 * pricing.CacheReadPer1M

	return inputCost + outputCost + cacheWriteCost + cacheReadCost
}

// CostDisplay returns a human-readable cost string (e.g., "$1.24", "$0.05")
func (c *ClaudeInstance) CostDisplay() string {
	cost := c.CalculateCost()
	if cost == 0 {
		return "-"
	}
	if cost < 0.01 {
		return "<$0.01"
	}
	return fmt.Sprintf("$%.2f", cost)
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
