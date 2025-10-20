# Migration from Python CLI to Go CLI

This document describes the transition from the Python-based CLI to the new Go-based CLI using Bubble Tea.

## Why Go + Bubble Tea?

1. **Better TUI Experience**: Bubble Tea provides a much more polished and interactive terminal UI compared to Click + Rich
2. **Single Binary**: Go compiles to a single binary with no runtime dependencies
3. **Performance**: Significantly faster startup and runtime performance
4. **Cross-platform**: Easy to distribute across Linux, macOS, and Windows
5. **Better Maintainability**: Strongly typed with excellent tooling

## What Changed

### Architecture

**Before (Python):**
```
cli/
├── habitmcp_cli/
│   ├── api/          # API client
│   ├── components/   # Empty (TUI was TODO)
│   ├── models/       # Pydantic models
│   ├── utils/        # Config & storage
│   └── main.py       # Click commands
```

**After (Go):**
```
go-cli/
├── internal/
│   ├── api/          # API client
│   ├── auth/         # Auth manager
│   ├── config/       # Config management
│   ├── models/       # Data models
│   └── ui/           # Bubble Tea TUI
└── main.go           # Entry point
```

### User Experience

**Before:**
- Command-line only interface
- Multiple commands: `habitmcp list`, `habitmcp add`, `habitmcp complete`
- Text-based output with tables
- TUI was planned but not implemented

**After:**
- Full interactive TUI by default
- Single command: `habitmcp`
- Beautiful, responsive interface
- Real-time updates and visual feedback
- Keyboard-driven navigation

### Features Comparison

| Feature | Python CLI | Go CLI |
|---------|-----------|---------|
| List habits | ✅ `habitmcp list` | ✅ Interactive list view |
| Add habits | ✅ `habitmcp add` | ✅ Interactive form |
| Complete habits | ✅ `habitmcp complete` | ✅ Toggle with space/enter |
| View stats | ✅ `habitmcp stats` | ✅ Inline in list view |
| Login/Register | ✅ Commands | ✅ Interactive screens |
| TUI | ❌ Not implemented | ✅ Full TUI |
| Offline mode | ⚠️ Partial | 🚧 Planned |
| Export data | ✅ CSV/JSON | 🚧 Planned |
| Config management | ✅ Commands | ✅ Config file |

### Dependencies

**Before (Python):**
- click
- rich
- httpx
- pydantic
- keyring
- textual (planned, not used)

**After (Go):**
- github.com/charmbracelet/bubbletea
- github.com/charmbracelet/bubbles
- github.com/charmbracelet/lipgloss
- github.com/zalando/go-keyring
- github.com/spf13/cobra

## Installation

### Old Way (Python)
```bash
cd cli
pip install -e .
habitmcp list
```

### New Way (Go)
```bash
make cli-build
./go-cli/habitmcp
# Or install globally
make cli-install
habitmcp
```

## Configuration

Both versions use the same config location:
- **Linux/macOS**: `~/.config/habitmcp/config.json`
- **Windows**: `%APPDATA%\habitmcp\config.json`

The configuration format is compatible, so your existing config will work with the Go CLI.

## Authentication

Both versions use the system keyring for secure token storage, so you won't need to re-authenticate if you're switching from the Python CLI.

## Next Steps

### Planned Features for Go CLI

1. **Offline Mode**: Full offline support with local storage
2. **Export**: Export habits to CSV/JSON
3. **Detailed Statistics**: More comprehensive stats view
4. **Calendar View**: Visual calendar showing completion history
5. **Custom Themes**: User-configurable color themes
6. **Habit Detail View**: Detailed view with charts and analytics
7. **Bulk Operations**: Complete/uncomplete multiple habits at once
8. **Search & Filter**: Advanced filtering and search
9. **Habit Templates**: Pre-configured habit templates
10. **Notifications**: Desktop notifications for reminders

### Migration Guide

If you're currently using the Python CLI:

1. **Build the Go CLI**:
   ```bash
   make cli-build
   ```

2. **Your data is safe**: All your habits are stored on the server, and the Go CLI uses the same API

3. **Authentication**: Your stored credentials will work automatically with the Go CLI

4. **Try it out**:
   ```bash
   ./go-cli/habitmcp
   ```

5. **Install globally** (optional):
   ```bash
   make cli-install
   ```

### Keeping the Python CLI

The Python CLI is still available in the `cli/` directory if you need it, but it won't receive new features. The Go CLI is now the primary CLI interface.

## Feedback

If you encounter any issues or have feature requests for the Go CLI, please open an issue on GitHub.
