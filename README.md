# prompthistory

[English](README.md) | [한국어](README.ko.md)

> View and search your AI coding assistant conversation history

A beautiful TUI (Terminal User Interface) for browsing conversation history from AI coding assistants like Claude Code and OpenCode.

<p align="center">
  <img src="./assets/demo.gif" alt="Demo" width="700">
</p>

## ✨ Features

- 🖥️ **Interactive TUI** - Navigate with vim-style keybindings
- 🔍 **Full-text search** - Find conversations instantly
- 📊 **Statistics** - View usage stats with visual charts
- 📁 **Smart grouping** - Sessions grouped by date (Today, Yesterday, This Week...)
- 🎨 **Beautiful UI** - Color-coded messages by role
- 🔌 **Multi-provider** - Support for multiple AI assistants

## 🤖 Supported Providers

| Provider | Status |
|----------|--------|
| [Claude Code](https://claude.ai/code) | ✅ Supported |
| [OpenCode](https://github.com/opencode-ai/opencode) | ✅ Supported |

## 📦 Installation

### Quick Install (Recommended)

```bash
curl -fsSL https://raw.githubusercontent.com/anthropics/prompthistory/main/install.sh | bash
```

### From Source

```bash
git clone https://github.com/anthropics/prompthistory
cd prompthistory
./install.sh
```

### Using Go

```bash
go install github.com/anthropics/prompthistory/cmd/prompthistory@latest
```

### Using Make

```bash
git clone https://github.com/anthropics/prompthistory
cd prompthistory
make install
```

## 🚀 Usage

### TUI Mode (Default)

Just run:

```bash
prompthistory
```

### CLI Mode

```bash
prompthistory list                  # List sessions
prompthistory show <session-id>     # Show session details
prompthistory search "keyword"      # Search across sessions
prompthistory stats                 # Show statistics
prompthistory export <id> -o file   # Export to markdown
```

## ⌨️ Keyboard Shortcuts

### Session List

| Key | Action |
|-----|--------|
| `↑` `k` | Move up |
| `↓` `j` | Move down |
| `Enter` | Open session |
| `/` | Search |
| `s` | Statistics |
| `g` | Toggle grouping |
| `r` | Refresh |
| `?` | Help |
| `q` | Quit |

### Session View

| Key | Action |
|-----|--------|
| `j` `k` | Scroll down/up |
| `Ctrl+d` `Ctrl+u` | Page down/up |
| `Esc` | Back to list |

### Search Mode

| Key | Action |
|-----|--------|
| `Enter` | Submit / Select |
| `Tab` | Switch focus |
| `Ctrl+u` | Clear input |
| `Esc` | Cancel |

## 📸 Screenshots

<details>
<summary>Session List</summary>

```
Sessions
────────────────────────────────────────

▸ Today (3 sessions)
  ────────────────────────────────────────
    CC Implement TUI for prompthistory
       45 messages • 2 hours ago

    CC Fix authentication bug
       12 messages • 5 hours ago

  Yesterday (2 sessions)
  ────────────────────────────────────────
    OC Add search functionality
       28 messages • yesterday
```

</details>

<details>
<summary>Statistics</summary>

```
Statistics Overview
═══════════════════════════════════════

Overview
Total Sessions:    142
Total Messages:    3,847

Sessions by Provider
Claude Code    ████████████████████████  138
OpenCode       ████                        4

Activity (Last 7 Days)
Mon 01/27      ▓▓▓▓▓▓▓▓▓▓  12
Tue 01/28      ▓▓▓▓▓▓▓     8
Wed 01/29      ▓▓▓▓▓▓▓▓▓▓▓▓▓▓  18
```

</details>

## ⚙️ Data Locations

prompthistory automatically detects data from:

| Provider | Location |
|----------|----------|
| Claude Code | `~/.claude/projects/` |
| OpenCode | `~/.opencode/sessions/` |

## 🛠️ Development

```bash
# Build
make build

# Run
./prompthistory

# Install locally
make install

# Clean
make clean
```

## 🤝 Contributing

Contributions are welcome!

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing`)
5. Open a Pull Request

### Adding a New Provider

1. Create a new package in `internal/provider/yourprovider/`
2. Implement `ProviderInterface` from `internal/model/types.go`
3. Register in `cmd/prompthistory/main.go`

## 📄 License

MIT License - see [LICENSE](LICENSE) for details.

## 🙏 Acknowledgments

Built with:
- [Bubble Tea](https://github.com/charmbracelet/bubbletea) - TUI framework
- [Bubbles](https://github.com/charmbracelet/bubbles) - TUI components
- [Lip Gloss](https://github.com/charmbracelet/lipgloss) - Styling
- [Cobra](https://github.com/spf13/cobra) - CLI framework
