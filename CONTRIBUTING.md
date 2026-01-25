# Contributing to CM

Contributions are welcome! This guide covers how to contribute, with special focus on adding support for new terminal emulators.

## Adding Terminal Support

CM uses a pluggable terminal interface that makes it straightforward to add support for new terminals. Currently supported: **iTerm2** and **Ghostty**.

### The Terminal Interface

All terminal integrations implement the `Terminal` interface defined in `internal/terminal/terminal.go`:

```go
type Terminal interface {
    // Name returns the display name (e.g., "Ghostty", "iTerm2")
    Name() string

    // IsRunning checks if the terminal application is currently running
    IsRunning() bool

    // DiscoverRunningSessions returns sessions with TTY info for process matching.
    // Return nil if the terminal doesn't support session enumeration.
    DiscoverRunningSessions() ([]Session, error)

    // FocusSession brings a session to the foreground.
    // Some terminals may only support app-level focus.
    FocusSession(session Session) error

    // StartClaudeInNewWindow opens a new terminal window and starts Claude
    // in the specified directory.
    StartClaudeInNewWindow(dir string) error
}
```

### Implementation Steps

1. **Create the implementation file**: `internal/terminal/<name>.go`

2. **Implement the interface**:
   - `Name()` - Return the terminal's display name
   - `IsRunning()` - Check if the terminal process is running (typically via AppleScript on macOS)
   - `DiscoverRunningSessions()` - Return sessions with TTY paths if the terminal exposes this (return `nil` if not supported)
   - `FocusSession()` - Bring the session/app to foreground via AppleScript
   - `StartClaudeInNewWindow()` - Open a new window and run `cd <dir> && claude`

3. **Add constructor to the registry** in `terminal.go`:
   ```go
   var registry = []func() Terminal{
       NewITerm,
       NewGhostty,
       NewYourTerminal,  // Add here
   }
   ```

### Example Implementations

- **iTerm2** (`iterm.go`) - Full-featured: session enumeration, tab matching, window/tab focus
- **Ghostty** (`ghostty.go`) - Minimal: app-level focus only, uses keystroke simulation for new windows

### Notes on AppleScript Limitations

Many terminals have limited or no AppleScript support:
- **Session enumeration**: Only some terminals (like iTerm2) expose TTY/session information
- **Tab/window focus**: Some terminals can only be activated at the app level
- **New window + command**: May require keystroke simulation if no native scripting support

It's fine to implement partial support - returning `nil` from `DiscoverRunningSessions()` is valid, and `FocusSession()` can just activate the app.

### Terminals We'd Love to Support

- Alacritty
- Kitty
- WezTerm
- Hyper
- Terminal.app

## General Guidelines

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/terminal-name`)
3. Make your changes
4. Run `make build` to ensure it compiles
5. Test with your terminal
6. Submit a Pull Request

## Questions?

Open an issue if you have questions about implementing support for a specific terminal.
