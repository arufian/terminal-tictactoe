# Terminal Tic-Tac-Toe — Implementation Plan

## Overview
Terminal UI tic-tac-toe game built in Go with Bubble Tea. Solo play against the computer with a difficulty selector: easy (random), medium (win/block heuristics), hard (minimax, unbeatable). The human is X and always moves first. Minimal v1: main menu, board view, keyboard input, game-over screen with rematch/quit. No score persistence, no themes.

## Requirements

### Functional
- [FR-1] Main menu with difficulty selection: Easy / Medium / Hard, plus Quit.
- [FR-2] Board view renders a 3x3 grid with current marks, cursor highlight, and position hints.
- [FR-3] Keyboard controls: arrows move cursor, Enter/Space places mark, q/Esc quits, r rematches on game over.
- [FR-4] Human plays X, always moves first, cannot move on occupied cells.
- [FR-5] Game detects win (row/col/diagonal) and draw, highlights the winning line, shows game-over message.
- [FR-6] Easy AI picks a uniformly random empty cell.
- [FR-7] Medium AI: wins immediately if possible, blocks opponent's immediate win, otherwise random.
- [FR-8] Hard AI uses minimax and never loses (win or draw against any play).
- [FR-9] Game-over screen shows result and offers Rematch (r) or Menu (m).
- [FR-10] Quit works from any screen; process exits with code 0.

### Non-functional
- [NFR-1] Single static binary; no external services or data files.
- [NFR-2] Renders without artifacts on macOS Terminal and iTerm2 (VT100-compatible output via Bubble Tea).
- [NFR-3] AI move computed in < 50ms (minimax on 3x3 is trivial; enforced by code simplicity, no async).
- [NFR-4] Unit test coverage for rules and all three AI strategies; model-level tests for UI transitions.

## Non-goals
- Two-player hotseat mode (v2).
- Score persistence / stats across sessions.
- Themes, settings screen, mouse input.
- Online play.

## Tech Stack
- Go 1.26 — single static binary, strong stdlib, fast startup.
- github.com/charmbracelet/bubbletea — TUI framework, Elm-architecture model/update/view; de facto standard.
- github.com/charmbracelet/lipgloss — styling/borders/centering for board rendering.
- github.com/charmbracelet/x/exp/teatest — Bubble Tea test harness for model-level E2E (scripted key input, output assertions).
- Standard library `testing` — unit tests; no extra assertion library needed at this size.

## Data Model
Single binary, no persistence. In-memory:

- `Cell` — enum: `Empty`, `X`, `O`.
- `Board` — `[9]Cell`, index 0-8 (row-major).
- `Player` — `X` (human) or `O` (AI).
- `Difficulty` — enum: `Easy`, `Medium`, `Hard`.
- `Model` (Bubble Tea) — current screen (`menu` / `game` / `gameOver`), board, cursor index, difficulty, winner, winning-line indices.

## Architecture
Layered single process:

- `main.go` — entry point; constructs the Bubble Tea program.
- `internal/game` — pure rules: move validation, winner detection, draw detection, winning-line extraction. No I/O.
- `internal/ai` — pure strategies: `Easy`, `Medium`, `Hard` implementing `Pick(Board) int`. No I/O, no UI knowledge.
- `internal/ui` — Bubble Tea model, update (key handling, AI turn dispatch), view rendering (menu, board, game over).
- `main.go` wires ui.Model into bubbletea.NewProgram.

Data flow: key event → ui.Update → validate via game → apply move → check terminal state → if AI turn, ai.Pick → apply → check → render via ui.View.

## Milestones

### M1: Scaffold
- [x] `go mod init` + add bubbletea, lipgloss, teatest deps.
- [x] `main.go` entry point running a placeholder model.
- [x] Menu screen (FR-1): difficulty list, up/down selection, enter to start, q quits.

### M2: Game rules
- [x] `internal/game`: Board type, Move validation (FR-4), Winner detection incl. winning line (FR-5), Draw detection.
- [x] Unit tests: all win lines, draw, invalid moves, empty board.

### M3: AI strategies
- [x] `internal/ai`: easy random (FR-6), medium win/block heuristic (FR-7), hard minimax (FR-8).
- [x] Unit tests: medium wins-when-able and blocks-when-forced (table-driven); hard never loses via exhaustive game-tree walk from every opening; hard prefers win over block.

### M4: UI wiring
- [x] Board view with cursor and marks (FR-2), key handling (FR-3), turn alternation with AI move.
- [x] Game-over screen, rematch/menu flow (FR-9), quit from any screen (FR-10).
- [x] Model tests: menu→game transition, AI replies after player move, occupied-cell rejection, rematch resets state, quit exits. (Direct Update-loop tests instead of teatest — same journey coverage, fewer deps.)

### M5: Build + verify
- [x] `go build`, lint (`go vet`), full test suite green.
- [x] Manual smoke run against acceptance criteria (tmux-driven: menu, game, AI turns, game-over, rematch, quit).

## Test Strategy
- Unit (`go test ./...`):
  - game: winner lines, draw, invalid move (FR-4, FR-5).
  - ai: easy returns valid empty cells; medium win/block behavior tables (FR-6, FR-7); hard unbeatable by exhaustive search (FR-8).
- Model/E2E (direct Update-loop scripted key sessions, maps FR-1..FR-3, FR-9, FR-10): menu selection, full game to win vs easy, occupied-cell rejection, rematch cycle, quit. View rendering asserted via View() string checks.
- Manual smoke (Phase 8): play one game per difficulty by hand.

## Acceptance Criteria
- [ ] Menu offers Easy/Medium/Hard and starts a game on Enter (FR-1).
- [ ] Board renders 3x3 with visible cursor; arrows move cursor; Enter places X only on empty cells (FR-2, FR-3, FR-4).
- [ ] AI responds with O after each player move, per selected difficulty (FR-6, FR-7, FR-8).
- [ ] Win shows highlighted line + message; draw shows draw message (FR-5).
- [ ] Game-over screen allows rematch and return to menu (FR-9).
- [ ] q quits cleanly from any screen (FR-10).
- [ ] `go test ./...` passes with rules + AI + model coverage.
- [ ] Hard AI never loses against exhaustive opponent search (verified by test).
