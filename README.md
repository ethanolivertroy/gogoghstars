# gogoghstars

A beautiful terminal user interface (TUI) for managing your GitHub starred repositories.

## Features

- Browse all your GitHub starred repositories
- Search and filter repos by name, description, language, topics, or tags
- Add custom tags to organize your stars
- Add personal notes to remember why you starred a repo
- Track review status (To Review / Reviewed)
- All metadata persists locally
- Keyboard-driven navigation

## Installation

```bash
go install github.com/ethanolivertroy/gogoghstars/cmd/gogoghstars@latest
```

Or build from source:

```bash
git clone https://github.com/ethanolivertroy/gogoghstars.git
cd gogoghstars
go build -o gogoghstars ./cmd/gogoghstars
```

## Setup

1. Create a GitHub personal access token with `read:user` scope at https://github.com/settings/tokens

2. Set the token as an environment variable:

```bash
export GITHUB_TOKEN=your_token_here
```

3. Run the application:

```bash
gogoghstars
```

## Keyboard Shortcuts

### List View
- `j/k` or `↓/↑` - Navigate repos
- `Enter` - View repo details
- `/` - Search/filter
- `t` - Add tag to selected repo
- `r` - Toggle review status
- `Ctrl+R` - Refresh from GitHub
- `?` - Show help
- `q` - Quit

### Detail View
- `Esc` or `q` - Back to list
- `t` - Edit tags
- `n` - Edit note
- `r` - Toggle review status
- `o` - Open in browser

## Tech Stack

Built with:
- [Bubble Tea](https://github.com/charmbracelet/bubbletea) - TUI framework
- [Lip Gloss](https://github.com/charmbracelet/lipgloss) - Styling
- [Bubbles](https://github.com/charmbracelet/bubbles) - TUI components
- [BoltDB](https://github.com/etcd-io/bbolt) - Local storage
- [go-github](https://github.com/google/go-github) - GitHub API client

## License

MIT
