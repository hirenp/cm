package claude

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/hirenp/cm/internal/model"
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

	// Track which sessions we've already found via sessions-index.json
	knownSessions := make(map[string]bool)

	entries, err := os.ReadDir(claudeProjectsDir)
	if err != nil {
		return nil, err
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		projectDir := filepath.Join(claudeProjectsDir, entry.Name())

		// First, try to parse sessions-index.json if it exists
		indexPath := filepath.Join(projectDir, "sessions-index.json")
		sessions, err := parseSessionsIndex(indexPath)
		if err == nil {
			// Only keep the most recent session per project+branch
			mostRecent := getMostRecentPerBranch(sessions)
			for _, s := range mostRecent {
				knownSessions[s.SessionID] = true
			}
			instances = append(instances, mostRecent...)
			continue
		}

		// If no sessions-index.json, discover sessions from JSONL files directly
		jsonlSessions := discoverSessionsFromJSONL(projectDir)
		for _, s := range jsonlSessions {
			if !knownSessions[s.SessionID] {
				knownSessions[s.SessionID] = true
				instances = append(instances, s)
			}
		}
	}

	return instances, nil
}

// getMostRecentPerBranch returns only the most recent session for each project+branch
func getMostRecentPerBranch(sessions []model.ClaudeInstance) []model.ClaudeInstance {
	best := make(map[string]model.ClaudeInstance)

	for _, s := range sessions {
		key := s.ProjectPath + ":" + s.GitBranch
		if existing, ok := best[key]; !ok || s.LastActivity.After(existing.LastActivity) {
			best[key] = s
		}
	}

	result := make([]model.ClaudeInstance, 0, len(best))
	for _, s := range best {
		result = append(result, s)
	}
	return result
}

// discoverSessionsFromJSONL discovers the most recent session from JSONL files
func discoverSessionsFromJSONL(projectDir string) []model.ClaudeInstance {
	entries, err := os.ReadDir(projectDir)
	if err != nil {
		return nil
	}

	// Find the most recently modified JSONL file
	var mostRecentFile string
	var mostRecentTime time.Time

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".jsonl") {
			continue
		}

		info, err := entry.Info()
		if err != nil {
			continue
		}

		if mostRecentFile == "" || info.ModTime().After(mostRecentTime) {
			mostRecentFile = entry.Name()
			mostRecentTime = info.ModTime()
		}
	}

	if mostRecentFile == "" {
		return nil
	}

	sessionID := strings.TrimSuffix(mostRecentFile, ".jsonl")
	jsonlPath := filepath.Join(projectDir, mostRecentFile)

	instance := parseJSONLHeader(jsonlPath, sessionID)
	if instance != nil {
		return []model.ClaudeInstance{*instance}
	}

	return nil
}

// parseJSONLHeader extracts session metadata from the first few lines of a JSONL file
func parseJSONLHeader(path string, sessionID string) *model.ClaudeInstance {
	file, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	buf := make([]byte, 0, 64*1024)
	scanner.Buffer(buf, 1024*1024)

	var instance *model.ClaudeInstance
	lineCount := 0
	maxLines := 10 // Only scan first few lines for metadata

	for scanner.Scan() && lineCount < maxLines {
		lineCount++
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}

		var entry struct {
			Type        string `json:"type"`
			SessionID   string `json:"sessionId"`
			Cwd         string `json:"cwd"`
			GitBranch   string `json:"gitBranch"`
			Timestamp   string `json:"timestamp"`
			IsSidechain bool   `json:"isSidechain"`
		}

		if err := json.Unmarshal(line, &entry); err != nil {
			continue
		}

		// Skip sidechain sessions
		if entry.IsSidechain {
			return nil
		}

		// Look for user or assistant entries that have project info
		if entry.Type == "user" || entry.Type == "assistant" {
			if entry.Cwd != "" && instance == nil {
				instance = &model.ClaudeInstance{
					SessionID:   sessionID,
					ProjectPath: entry.Cwd,
					ProjectName: extractProjectName(entry.Cwd),
					GitBranch:   entry.GitBranch,
				}

				// Parse timestamp for last activity
				if entry.Timestamp != "" {
					if t, err := time.Parse(time.RFC3339, entry.Timestamp); err == nil {
						instance.LastActivity = t
					}
				}
			}
		}
	}

	// If we found an instance, get the file modification time for last activity
	if instance != nil {
		if info, err := os.Stat(path); err == nil {
			instance.LastActivity = info.ModTime()
		}
	}

	return instance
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

// SessionTokenData contains all token usage data for a session
type SessionTokenData struct {
	InputTokens         int
	OutputTokens        int
	CacheCreationTokens int
	CacheReadTokens     int
	Model               string
	LastActivity        time.Time
}

// EnrichWithTokens adds token usage, cost data, and accurate last activity to instances
func EnrichWithTokens(instances []model.ClaudeInstance) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return
	}

	projectsDir := filepath.Join(homeDir, ".claude", "projects")

	for i := range instances {
		if instances[i].SessionID == "" {
			continue
		}

		// Find the JSONL file for this session and parse all token data
		tokenData := findAndParseSessionData(projectsDir, instances[i].SessionID)
		instances[i].InputTokens = tokenData.InputTokens
		instances[i].OutputTokens = tokenData.OutputTokens
		instances[i].CacheCreationTokens = tokenData.CacheCreationTokens
		instances[i].CacheReadTokens = tokenData.CacheReadTokens
		instances[i].Model = tokenData.Model
		if !tokenData.LastActivity.IsZero() {
			instances[i].LastActivity = tokenData.LastActivity
		}
	}
}

// findAndParseSessionData locates the session JSONL file and returns all token data
func findAndParseSessionData(projectsDir, sessionID string) SessionTokenData {
	// Session files are stored as <projects-dir>/<project-hash>/<session-id>.jsonl
	entries, err := os.ReadDir(projectsDir)
	if err != nil {
		return SessionTokenData{}
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		jsonlPath := filepath.Join(projectsDir, entry.Name(), sessionID+".jsonl")
		if _, err := os.Stat(jsonlPath); err == nil {
			return parseSessionData(jsonlPath)
		}
	}

	return SessionTokenData{}
}

// parseSessionData reads a JSONL file and returns all token usage data
func parseSessionData(path string) SessionTokenData {
	file, err := os.Open(path)
	if err != nil {
		return SessionTokenData{}
	}
	defer file.Close()

	var data SessionTokenData

	scanner := bufio.NewScanner(file)
	// Increase buffer size for large lines
	buf := make([]byte, 0, 64*1024)
	scanner.Buffer(buf, 1024*1024)

	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}

		// Parse entry to get type, tokens, model, and timestamp
		var entry struct {
			Type      string `json:"type"`
			Timestamp string `json:"timestamp"`
			Message   *struct {
				Model string `json:"model"`
				Usage *struct {
					InputTokens              int `json:"input_tokens"`
					OutputTokens             int `json:"output_tokens"`
					CacheCreationInputTokens int `json:"cache_creation_input_tokens"`
					CacheReadInputTokens     int `json:"cache_read_input_tokens"`
				} `json:"usage"`
			} `json:"message"`
			Data *struct {
				NormalizedMessages []struct {
					Message *struct {
						Model string `json:"model"`
						Usage *struct {
							InputTokens              int `json:"input_tokens"`
							OutputTokens             int `json:"output_tokens"`
							CacheCreationInputTokens int `json:"cache_creation_input_tokens"`
							CacheReadInputTokens     int `json:"cache_read_input_tokens"`
						} `json:"usage"`
					} `json:"message"`
				} `json:"normalizedMessages"`
			} `json:"data"`
		}

		if err := json.Unmarshal(line, &entry); err != nil {
			continue
		}

		// Track last activity from user messages (actual user interaction)
		if entry.Type == "user" && entry.Timestamp != "" {
			if t, err := time.Parse(time.RFC3339, entry.Timestamp); err == nil {
				if t.After(data.LastActivity) {
					data.LastActivity = t
				}
			}
		}

		// Sum tokens from assistant messages
		if entry.Type == "assistant" && entry.Message != nil && entry.Message.Usage != nil {
			data.InputTokens += entry.Message.Usage.InputTokens
			data.OutputTokens += entry.Message.Usage.OutputTokens
			data.CacheCreationTokens += entry.Message.Usage.CacheCreationInputTokens
			data.CacheReadTokens += entry.Message.Usage.CacheReadInputTokens
			// Capture model from the most recent message
			if entry.Message.Model != "" {
				data.Model = entry.Message.Model
			}
		}

		// Sum tokens from subagent (progress) entries
		if entry.Type == "progress" && entry.Data != nil {
			for _, nm := range entry.Data.NormalizedMessages {
				if nm.Message != nil && nm.Message.Usage != nil {
					data.InputTokens += nm.Message.Usage.InputTokens
					data.OutputTokens += nm.Message.Usage.OutputTokens
					data.CacheCreationTokens += nm.Message.Usage.CacheCreationInputTokens
					data.CacheReadTokens += nm.Message.Usage.CacheReadInputTokens
					if nm.Message.Model != "" {
						data.Model = nm.Message.Model
					}
				}
			}
		}
	}

	return data
}
