# ches.sh - Charm Bracelet Wish App

A terminal chess game served over SSH using the Charm Bracelet stack.

## Architecture

```
chessh/
├── cmd/server/main.go      # SSH server entry point (Wish)
├── internal/
│   ├── game/model.go       # Bubble Tea model (TUI state machine)
│   ├── chess/
│   │   ├── types.go        # Pieces, colors, positions
│   │   └── board.go        # Board state, move validation, game rules
│   └── ui/styles.go        # Lipgloss styles, board rendering
└── go.mod
```

## Stack

| Component | Library | Purpose |
|-----------|---------|---------|
| SSH Server | `wish` | Serves TUI apps over SSH |
| TUI Framework | `bubbletea` | Elm-architecture state management |
| Styling | `lipgloss` | Terminal styling & layout |
| Components | `bubbles` | Reusable TUI components (help) |

## Running

```bash
# Generate host key
mkdir -p .ssh && ssh-keygen -t ed25519 -f .ssh/id_ed25519 -N ""

# Run server
go run ./cmd/server

# Connect from another terminal
ssh localhost -p 2222
```

## Controls

| Key | Action |
|-----|--------|
| `↑/k/w` | Move cursor up |
| `↓/j/s` | Move cursor down |
| `←/h/a` | Move cursor left |
| `→/l/d` | Move cursor right |
| `Enter/Space` | Select piece / Move |
| `Esc` | Cancel selection |
| `n` | New game |
| `q` | Quit |

## Features

- Full chess rules (check, checkmate, stalemate)
- Pawn promotion (auto-promotes to queen)
- Visual move highlighting
- Player identification via SSH username
