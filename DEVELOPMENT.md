# Development Guide

## Features

- **Dashboard View**: See all your Claude Code instances at a glance
- **Status Indicators**: Running (●) vs Stopped (○) instances
- **Quick Navigation**: Jump to any instance with Enter (focuses terminal tab)
- **Resume Sessions**: Start stopped projects in a new terminal window with `s`
- **Filter Instances**: Quickly find instances by project name or branch with `/`
- **Token Usage**: View output token count for each session (e.g., "12.5k", "1.2M")
- **Session History**: Shows recent sessions even after they've stopped
- **Crash Recovery**: Persists state for recovery after unexpected termination

## How It Works

1. **Process Detection**: Finds running `claude` processes using `pgrep`
2. **Terminal Matching**: Gets the TTY for each process and matches it to terminal sessions via AppleScript (iTerm2 has full session matching; Ghostty brings the app to focus)
3. **Session Discovery**: Parses `~/.claude/projects/*/sessions-index.json` for session metadata
4. **Token Parsing**: Reads session JSONL files to sum output tokens from assistant messages
5. **State Persistence**: Saves known instances to `~/.config/cm/state.json` for crash recovery

## Project Structure

```
cm/
├── main.go                 # Entry point
├── cmd/
│   └── root.go             # Cobra CLI setup and orchestration
├── internal/
│   ├── model/
│   │   └── instance.go     # ClaudeInstance data model
│   ├── claude/
│   │   └── session.go      # Parse Claude session files and token usage
│   ├── terminal/
│   │   ├── terminal.go     # Terminal interface and registry
│   │   ├── iterm.go        # iTerm2 implementation
│   │   └── ghostty.go      # Ghostty implementation
│   ├── iterm/
│   │   ├── applescript.go  # AppleScript utilities
│   │   └── matcher.go      # Match processes to terminal tabs
│   ├── state/
│   │   └── persistence.go  # State file management
│   └── ui/
│       ├── app.go          # Bubbletea app setup
│       ├── model.go        # TUI state and keybindings
│       ├── view.go         # Dashboard rendering
│       └── styles.go       # Lipgloss styles
├── Makefile
├── go.mod
└── go.sum
```

## Keybindings

| Key | Action |
|-----|--------|
| `j` / `↓` | Move cursor down |
| `k` / `↑` | Move cursor up |
| `Enter` | Jump to selected instance (focuses terminal tab) |
| `s` | Start/resume a stopped project in a new terminal window |
| `/` | Filter instances by project name or branch |
| `Esc` | Clear filter |
| `r` | Refresh the list |
| `q` / `Ctrl+C` | Quit |

## Building from Source

### Requirements

- Go 1.23+
- macOS (uses AppleScript for terminal integration)
- iTerm2 or Ghostty terminal

### Build Commands

```bash
# Build binary to bin/cm
make build

# Install to $GOPATH/bin
make install

# Install to /usr/local/bin (requires sudo)
make install-global
```

### CLI Options

```bash
# Run the dashboard
cm

# Show version
cm --version

# Show help
cm --help
```

## Contributing

Contributions are welcome! See [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines, including how to add support for new terminal emulators.

## Acknowledgments

- Built with [Bubbletea](https://github.com/charmbracelet/bubbletea) - A powerful TUI framework
- Styled with [Lipgloss](https://github.com/charmbracelet/lipgloss) - Style definitions for terminal apps
- CLI powered by [Cobra](https://github.com/spf13/cobra) - A CLI library for Go
