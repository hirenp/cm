package claude

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/hpanchasara/cm/internal/model"
)

// SessionsIndex represents the structure of sessions-index.json
type SessionsIndex struct {
	Version int            `json:"version"`
	Entries []SessionEntry `json:"entries"`
}

// SessionEntry represents a single session entry in the index
type SessionEntry struct {
	SessionID    string `json:"sessionId"`
	FullPath     string `json:"fullPath"`
	FileMtime    int64  `json:"fileMtime"`
	FirstPrompt  string `json:"firstPrompt"`
	MessageCount int    `json:"messageCount"`
	Created      string `json:"created"`
	Modified     string `json:"modified"`
	GitBranch    string `json:"gitBranch"`
	ProjectPath  string `json:"projectPath"`
	IsSidechain  bool   `json:"isSidechain"`
}

// DiscoverSessions finds all Claude sessions from ~/.claude/projects/
func DiscoverSessions() ([]model.ClaudeInstance, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	claudeProjectsDir := filepath.Join(homeDir, ".claude", "projects")
	var instances []model.ClaudeInstance

	// Find all sessions-index.json files
	entries, err := os.ReadDir(claudeProjectsDir)
	if err != nil {
		return nil, err
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		indexPath := filepath.Join(claudeProjectsDir, entry.Name(), "sessions-index.json")
		sessions, err := parseSessionsIndex(indexPath)
		if err != nil {
			// Skip directories without valid sessions-index.json
			continue
		}

		instances = append(instances, sessions...)
	}

	return instances, nil
}

// parseSessionsIndex parses a sessions-index.json file
func parseSessionsIndex(path string) ([]model.ClaudeInstance, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var index SessionsIndex
	if err := json.Unmarshal(data, &index); err != nil {
		return nil, err
	}

	var instances []model.ClaudeInstance
	for _, entry := range index.Entries {
		if entry.IsSidechain {
			continue // Skip sidechain sessions
		}

		instance := model.ClaudeInstance{
			SessionID:   entry.SessionID,
			ProjectPath: entry.ProjectPath,
			ProjectName: extractProjectName(entry.ProjectPath),
			GitBranch:   entry.GitBranch,
			FirstPrompt: truncatePrompt(entry.FirstPrompt, 100),
		}

		// Parse modified time
		if entry.Modified != "" {
			if t, err := time.Parse(time.RFC3339, entry.Modified); err == nil {
				instance.LastActivity = t
			}
		}

		instances = append(instances, instance)
	}

	return instances, nil
}

// extractProjectName extracts the project name from a full path
func extractProjectName(projectPath string) string {
	if projectPath == "" {
		return "unknown"
	}
	return filepath.Base(projectPath)
}

// truncatePrompt truncates a prompt to maxLen characters
func truncatePrompt(prompt string, maxLen int) string {
	// Replace newlines with spaces
	prompt = strings.ReplaceAll(prompt, "\n", " ")
	prompt = strings.TrimSpace(prompt)

	if len(prompt) <= maxLen {
		return prompt
	}
	return prompt[:maxLen-3] + "..."
}

// GetMostRecentSessions returns the N most recent sessions sorted by last activity
func GetMostRecentSessions(sessions []model.ClaudeInstance, limit int) []model.ClaudeInstance {
	if len(sessions) <= limit {
		return sessions
	}

	// Sort by last activity (most recent first)
	sorted := make([]model.ClaudeInstance, len(sessions))
	copy(sorted, sessions)

	for i := 0; i < len(sorted)-1; i++ {
		for j := i + 1; j < len(sorted); j++ {
			if sorted[j].LastActivity.After(sorted[i].LastActivity) {
				sorted[i], sorted[j] = sorted[j], sorted[i]
			}
		}
	}

	return sorted[:limit]
}

// DeduplicateSessions removes duplicate sessions keeping the most recent
func DeduplicateSessions(sessions []model.ClaudeInstance) []model.ClaudeInstance {
	seen := make(map[string]model.ClaudeInstance)

	for _, s := range sessions {
		key := s.ProjectPath + ":" + s.GitBranch
		if existing, ok := seen[key]; ok {
			// Keep the more recent one
			if s.LastActivity.After(existing.LastActivity) {
				seen[key] = s
			}
		} else {
			seen[key] = s
		}
	}

	result := make([]model.ClaudeInstance, 0, len(seen))
	for _, s := range seen {
		result = append(result, s)
	}
	return result
}
