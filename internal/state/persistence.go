package state

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"github.com/hpanchasara/cm/internal/model"
)

// State represents the persisted application state
type State struct {
	KnownInstances []model.ClaudeInstance `json:"known_instances"`
	LastScan       time.Time              `json:"last_scan"`
}

// DefaultStatePath returns the default state file path
func DefaultStatePath() string {
	homeDir, _ := os.UserHomeDir()
	return filepath.Join(homeDir, ".config", "cm", "state.json")
}

// Load loads the state from disk
func Load() (*State, error) {
	return LoadFrom(DefaultStatePath())
}

// LoadFrom loads the state from a specific path
func LoadFrom(path string) (*State, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &State{}, nil
		}
		return nil, err
	}

	var state State
	if err := json.Unmarshal(data, &state); err != nil {
		return nil, err
	}

	return &state, nil
}

// Save saves the state to disk
func Save(state *State) error {
	return SaveTo(state, DefaultStatePath())
}

// SaveTo saves the state to a specific path
func SaveTo(state *State, path string) error {
	// Ensure directory exists
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}

// MergeInstances merges new instances with known instances from state
// Only merges known instances from the last 7 days to prevent unbounded growth
func MergeInstances(current []model.ClaudeInstance, known []model.ClaudeInstance) []model.ClaudeInstance {
	// Create a map of current instances by project path + branch
	currentMap := make(map[string]model.ClaudeInstance)
	for _, inst := range current {
		key := inst.ProjectPath + ":" + inst.GitBranch
		currentMap[key] = inst
	}

	// Only consider known instances from the last 7 days
	cutoff := time.Now().Add(-7 * 24 * time.Hour)

	// Add known instances that aren't in current (as stopped)
	for _, inst := range known {
		// Skip old instances
		if inst.LastActivity.Before(cutoff) {
			continue
		}
		key := inst.ProjectPath + ":" + inst.GitBranch
		if _, exists := currentMap[key]; !exists {
			inst.Running = false
			currentMap[key] = inst
		}
	}

	// Convert back to slice
	result := make([]model.ClaudeInstance, 0, len(currentMap))
	for _, inst := range currentMap {
		result = append(result, inst)
	}

	return result
}

// UpdateState updates the state with current instances
func UpdateState(instances []model.ClaudeInstance) error {
	state := &State{
		KnownInstances: instances,
		LastScan:       time.Now(),
	}
	return Save(state)
}
