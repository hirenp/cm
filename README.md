# CM - Claude Manager

Running multiple Claude Code sessions? Manage them all in one place.

![License](https://img.shields.io/badge/license-MIT-blue.svg)
![Go Version](https://img.shields.io/badge/go-%3E%3D1.23-blue)
![Platform](https://img.shields.io/badge/platform-macOS-lightgrey)

## Features

- **Dashboard View**: See all your Claude Code instances at a glance
- **Status Indicators**: Running (●) vs Stopped (○) instances
- **Quick Navigation**: Jump to any instance with Enter (focuses iTerm2 tab)
- **Resume Sessions**: Start stopped projects in a new iTerm window with `s`
- **Filter Instances**: Quickly find instances by project name or branch with `/`
- **Token Usage**: View output token count for each session (e.g., "12.5k", "1.2M")
- **Session History**: Shows recent sessions even after they've stopped
- **Crash Recovery**: Persists state for recovery after unexpected termination

## Screenshot

```
┌────────────────────────────────────────────────────────────────────┐
│  CM - Claude Manager                                               │
├────────────────────────────────────────────────────────────────────┤
│  #  │ Status │ Project             │ Branch    │ Activity │ Tokens │
│ ────┼────────┼─────────────────────┼───────────┼──────────┼────────│
│ > 1 │   ●    │ infra/platform      │ main      │ 2m ago   │ 45.2k  │
│   2 │   ●    │ finery              │ feature-x │ 15m ago  │ 12.1k  │
│   3 │   ○    │ terraform           │ main      │ 1h ago   │ 8.3k   │
├────────────────────────────────────────────────────────────────────┤
│ ~/git/infra/platform @ main                                        │
│ Prompt: "Fix authentication bug in CI pipeline"                    │
└────────────────────────────────────────────────────────────────────┘
```

## Requirements

- macOS (uses AppleScript for iTerm2 integration)
- iTerm2 terminal emulator
- Go 1.23+ (for building from source)
- Claude Code CLI

## Installation

### From Source

```bash
git clone https://github.com/hpanchasara/cm.git
cd cm
make build
```

The binary will be at `bin/cm`.

### Install to PATH

```bash
# Install to $GOPATH/bin
make install

# Or install to /usr/local/bin (requires sudo)
make install-global
```

## Usage

```bash
# Run the dashboard
cm

# Show version
cm --version

# Show help
cm --help
```

### Keybindings

| Key | Action |
|-----|--------|
| `j` / `↓` | Move cursor down |
| `k` / `↑` | Move cursor up |
| `Enter` | Jump to selected instance (focuses iTerm2 tab) |
| `s` | Start/resume a stopped project in a new iTerm window |
| `/` | Filter instances by project name or branch |
| `Esc` | Clear filter |
| `r` | Refresh the list |
| `q` / `Ctrl+C` | Quit |

## How It Works

1. **Process Detection**: Finds running `claude` processes using `pgrep`
2. **TTY Matching**: Gets the TTY for each process and matches it to iTerm2 sessions via AppleScript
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
│   ├── iterm/
│   │   ├── applescript.go  # iTerm2 AppleScript integration
│   │   └── matcher.go      # Match processes to iTerm tabs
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

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Acknowledgments

- Built with [Bubbletea](https://github.com/charmbracelet/bubbletea) - A powerful TUI framework
- Styled with [Lipgloss](https://github.com/charmbracelet/lipgloss) - Style definitions for terminal apps
- CLI powered by [Cobra](https://github.com/spf13/cobra) - A CLI library for Go
