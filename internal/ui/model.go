package ui

import (
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"

	"tictactoe/internal/ai"
	"tictactoe/internal/game"
)

type screen int

const (
	screenMenu screen = iota
	screenGame
	screenGameOver
)

type Model struct {
	screen     screen
	width      int
	height     int
	menuIdx    int
	diff       ai.Difficulty
	board      game.Board
	cursor     int
	turn       game.Player
	over       bool
	winner     *game.Player
	winLine    *[3]int
	aiThinking bool
	quitting   bool
}

func New() Model {
	return Model{screen: screenMenu}
}

func (m Model) Init() tea.Cmd { return nil }

type aiMoveMsg struct{}

func aiMoveCmd() tea.Cmd {
	return func() tea.Msg { return aiMoveMsg{} }
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		return m, nil

	case aiMoveMsg:
		if m.screen != screenGame || m.over || !m.aiThinking {
			return m, nil
		}
		idx := ai.Pick(m.board, m.diff)
		_ = m.board.Move(idx, game.AI)
		m.aiThinking = false
		m.turn = game.Human
		return m.checkOver(false)

	case tea.KeyMsg:
		if key.Matches(msg, quitKeys) {
			m.quitting = true
			return m, tea.Quit
		}
		switch m.screen {
		case screenMenu:
			return m.updateMenu(msg)
		case screenGame:
			return m.updateGame(msg)
		case screenGameOver:
			return m.updateGameOver(msg)
		}
	}
	return m, nil
}

var quitKeys = key.NewBinding(key.WithKeys("q", "ctrl+c"))

func (m Model) updateMenu(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "up", "k":
		m.menuIdx = (m.menuIdx + len(menuItems) - 1) % len(menuItems)
	case "down", "j":
		m.menuIdx = (m.menuIdx + 1) % len(menuItems)
	case "enter":
		switch m.menuIdx {
		case 0:
			m.diff = ai.Easy
		case 1:
			m.diff = ai.Medium
		case 2:
			m.diff = ai.Hard
		default:
			m.quitting = true
			return m, tea.Quit
		}
		m.startGame()
	}
	return m, nil
}

func (m Model) updateGame(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.aiThinking {
		return m, nil
	}
	switch msg.String() {
	case "up", "k":
		if m.cursor >= 3 {
			m.cursor -= 3
		}
	case "down", "j":
		if m.cursor < 6 {
			m.cursor += 3
		}
	case "left", "h":
		if m.cursor%3 > 0 {
			m.cursor--
		}
	case "right", "l":
		if m.cursor%3 < 2 {
			m.cursor++
		}
	case "enter", " ":
		if m.over {
			return m, nil
		}
		if err := m.board.Move(m.cursor, game.Human); err != nil {
			return m, nil // occupied: ignore
		}
		m.turn = game.AI
		return m.checkOver(true)
	}
	return m, nil
}

func (m Model) updateGameOver(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "r":
		m.startGame()
	case "m":
		m.screen = screenMenu
	}
	return m, nil
}

func (m *Model) startGame() {
	m.screen = screenGame
	m.board = game.Board{}
	m.cursor = 4
	m.turn = game.Human
	m.over = false
	m.winner = nil
	m.winLine = nil
	m.aiThinking = false
}

// checkOver checks terminal state after the just-applied move; if the game
// continues and it is the AI's turn, dispatches the AI move command.
func (m Model) checkOver(aiNext bool) (tea.Model, tea.Cmd) {
	if over, w, line := m.board.Over(); over {
		m.over = true
		m.winner = w
		m.winLine = &line
		m.screen = screenGameOver
		return m, nil
	}
	if aiNext {
		m.aiThinking = true
		return m, aiMoveCmd()
	}
	return m, nil
}

func (m Model) View() string {
	if m.quitting {
		return ""
	}
	switch m.screen {
	case screenMenu:
		return renderMenu(m)
	case screenGame, screenGameOver:
		return renderBoard(m)
	}
	return ""
}
