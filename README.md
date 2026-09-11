# Terminal Tic-Tac-Toe

Play tic-tac-toe against the computer, right in your terminal. You are X and you always move first — pick your opponent wisely.

## Screenshots

### Main menu

![Main menu](docs/screenshots/menu.png)

### In game

![In game](docs/screenshots/board.png)

### Game over

![Game over](docs/screenshots/gameover.png)

## Features

- Three AI difficulties: **Easy** (random moves), **Medium** (wins when it can, blocks yours, otherwise random), **Hard** (minimax — unbeatable, the best you can get is a draw)
- Win detection across rows, columns and diagonals with the winning line highlighted
- Rematch or return to menu from the game-over screen
- Keyboard-driven, single static binary, no external services

## Install

Requires [Go](https://go.dev) 1.25+:

```sh
go install github.com/arufian/terminal-tictactoe@latest
```

Or build from source:

```sh
git clone https://github.com/arufian/terminal-tictactoe.git
cd terminal-tictactoe
go build -o tictactoe .
./tictactoe
```

## Controls

| Key | Action |
| --- | --- |
| `↑` / `↓` | Move menu selection |
| `←` `↑` `↓` `→` | Move board cursor |
| `Enter` / `Space` | Select menu item / place your mark |
| `r` | Rematch (game over screen) |
| `m` | Back to menu (game over screen) |
| `q` / `Ctrl+C` | Quit from any screen |

## Development

Run the test suite (rules, all three AI strategies, and UI model transitions):

```sh
go test ./...
```

## Tech

Built in Go with [Bubble Tea](https://github.com/charmbracelet/bubbletea) and [Lip Gloss](https://github.com/charmbracelet/lipgloss). Game rules live in `internal/game`, AI strategies in `internal/ai`, and the TUI in `internal/ui`.
