# HabitMCP TUI

![HabitMCP Screenshot](habitmcp_screenshot.png)

A beautiful terminal-based habit tracking application built with [Bubble Tea](https://github.com/charmbracelet/bubbletea).

This TUI works with the backend/API of [habitmcp.com](https://habitmcp.com). The cool part is that HabitMCP has an MCP server, so you can use your habit data with Claude or your favourite agent framework to build your own AI health coach. HabitMCP allows import and export of your data, and the service is completely free.

## Features

- 🎨 **Beautiful TUI** - Interactive terminal UI with Bubble Tea
- 🔐 **Secure Authentication** - Login/Register with secure token storage using system keyring
- ✅ **Habit Management** - Create, complete, and track habits
- 📊 **Real-time Stats** - View streaks, completion rates, and progress
- 🔄 **API Integration** - Syncs with HabitMCP backend
- ⌨️ **Keyboard Navigation** - Full keyboard support for efficient workflow

## Installation

### Using go install

```bash
go install github.com/jpzk/habitmcp-tui@latest
```

### From Source

```bash
git clone https://github.com/jpzk/habitmcp-tui.git
cd habitmcp-tui
go build -o habitmcp .
sudo cp habitmcp /usr/local/bin/
```

### Requirements

- Go 1.23 or higher
- Access to HabitMCP API (default: https://habitmcp.com/api)

## Usage

### Starting the TUI

Simply run:

```bash
habitmcp
```

This will launch the interactive terminal interface.

### First Time Setup

1. When you first launch the app, you'll see the login screen
2. Press `Ctrl+R` to toggle between login and registration
3. Enter your credentials and press `Enter`
4. Your authentication token will be securely stored in your system keyring

### Navigation

#### Login Screen
- `Tab` / `Shift+Tab` - Switch between username and password fields
- `Ctrl+R` - Toggle between login and registration
- `Enter` - Submit credentials
- `Ctrl+C` - Quit

#### Habits List
- `↑` / `↓` - Navigate between habits
- `Space` / `Enter` - Toggle habit completion for today
- `a` - Add new habit
- `r` - Refresh habits from server
- `q` - Quit application

#### Add Habit Screen
- `Tab` / `Shift+Tab` - Navigate between fields
- `Enter` - Move to next field / Create habit
- `Esc` - Cancel and return to habits list

## Configuration

The CLI stores configuration in:
- **Linux/macOS**: `~/.config/habitmcp/config.json`
- **Windows**: `%APPDATA%\habitmcp\config.json`

Configuration options:
```json
{
  "api_url": "https://habitmcp.com/api",
  "theme": "dark",
  "auto_sync": true,
  "sync_interval": 300,
  "offline_mode": false,
  "notifications": true,
  "current_username": "your_username"
}
```

## Authentication

Authentication tokens are securely stored in your system's keyring:
- **Linux**: Secret Service API (GNOME Keyring, KWallet)
- **macOS**: Keychain
- **Windows**: Credential Manager

## Development

### Project Structure

```
habitmcp-tui/
├── main.go                    # Entry point
├── internal/
│   ├── api/
│   │   └── client.go         # API client
│   ├── auth/
│   │   └── auth.go           # Authentication manager
│   ├── config/
│   │   └── config.go         # Configuration management
│   ├── models/
│   │   └── habit.go          # Data models
│   └── ui/
│       └── ui.go             # Bubble Tea UI
├── go.mod
└── README.md
```

### Building

```bash
go build -o habitmcp .
```

### Running Tests

```bash
go test ./...
```

### Dependencies

- [Bubble Tea](https://github.com/charmbracelet/bubbletea) - TUI framework
- [Bubbles](https://github.com/charmbracelet/bubbles) - TUI components
- [Lip Gloss](https://github.com/charmbracelet/lipgloss) - Styling
- [go-keyring](https://github.com/zalando/go-keyring) - Secure credential storage
- [Cobra](https://github.com/spf13/cobra) - CLI framework

## Troubleshooting

### "Error: Authentication failed"
- Make sure you're registered on the HabitMCP platform
- Check that the API URL is correct in your config
- Try logging out and logging back in

### "Error: Network error"
- Verify internet connection
- Check if the API server is accessible
- Ensure firewall/proxy settings allow connections

### Keyring Access Issues
- **Linux**: Install `gnome-keyring` or `kwallet`
- **macOS**: Keychain should work by default
- **Windows**: No additional setup needed

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## License

MIT
