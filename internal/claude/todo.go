package claude

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/hpanchasara/cm/internal/model"
)

// TodoItem represents a single todo item
type TodoItem struct {
	Content    string `json:"content"`
	Status     string `json:"status"`
	ActiveForm string `json:"activeForm"`
}

// LoadTodos loads todo items for a given session ID
func LoadTodos(sessionID string) ([]TodoItem, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	todosDir := filepath.Join(homeDir, ".claude", "todos")
	entries, err := os.ReadDir(todosDir)
	if err != nil {
		return nil, err
	}

	// Look for files that start with the session ID
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if strings.HasPrefix(entry.Name(), sessionID) {
			todoPath := filepath.Join(todosDir, entry.Name())
			return parseTodoFile(todoPath)
		}
	}

	return nil, nil // No todos found
}

// parseTodoFile parses a todo JSON file
func parseTodoFile(path string) ([]TodoItem, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var todos []TodoItem
	if err := json.Unmarshal(data, &todos); err != nil {
		return nil, err
	}

	return todos, nil
}

// EnrichWithTodos adds todo information to instances
func EnrichWithTodos(instances []model.ClaudeInstance) {
	for i := range instances {
		todos, err := LoadTodos(instances[i].SessionID)
		if err != nil || len(todos) == 0 {
			continue
		}

		instances[i].TodoTotal = len(todos)
		completed := 0
		var currentTask string

		for _, todo := range todos {
			if todo.Status == "completed" {
				completed++
			} else if todo.Status == "in_progress" && currentTask == "" {
				currentTask = todo.Content
			}
		}

		instances[i].TodoCompleted = completed
		instances[i].CurrentTask = currentTask
	}
}
