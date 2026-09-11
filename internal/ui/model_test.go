package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"tictactoe/internal/ai"
	"tictactoe/internal/game"
)

func step(m Model, msg tea.Msg) (Model, tea.Cmd) {
	nm, cmd := m.Update(msg)
	return nm.(Model), cmd
}

func press(m Model, key string) (Model, tea.Cmd) {
	return step(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)})
}

func keyEnter(m Model) (Model, tea.Cmd) {
	return step(m, tea.KeyMsg{Type: tea.KeyEnter})
}

func drainAI(m Model, cmd tea.Cmd) Model {
	// Run AI move messages until no cmd returned (turn back to human or game over).
	for i := 0; i < 10; i++ {
		if cmd == nil {
			return m
		}
		msg := cmd()
		if _, ok := msg.(aiMoveMsg); !ok {
			return m
		}
		m, cmd = step(m, msg)
	}
	return m
}

func startGame(m Model, menuIdx int) Model {
	m.menuIdx = menuIdx
	m.width, m.height = 80, 24
	m, _ = keyEnter(m)
	if m.screen != screenGame {
		panic("did not enter game")
	}
	return m
}

func TestMenuNavigationAndQuitItem(t *testing.T) {
	m := New()
	m.width, m.height = 80, 24
	m.menuIdx = 3 // Quit
	m, cmd := keyEnter(m)
	if !m.quitting {
		t.Error("selecting Quit should set quitting")
	}
	if cmd == nil {
		t.Error("selecting Quit should return tea.Quit cmd")
	}
}

func TestMenuStartsGame(t *testing.T) {
	m := startGame(New(), 0) // Easy
	if m.diff != ai.Easy {
		t.Errorf("diff = %v, want Easy", m.diff)
	}
	if m.screen != screenGame {
		t.Errorf("screen = %v, want game", m.screen)
	}
}

func TestOccupiedCellRejected(t *testing.T) {
	m := startGame(New(), 0)
	m.cursor = 0
	m, _ = keyEnter(m)
	m = drainAI(m, nil)
	if m.board[0] != game.X {
		t.Fatalf("expected X at 0, got %v", m.board[0])
	}
	before := m.board
	m, cmd := keyEnter(m)
	if cmd != nil {
		t.Error("occupied-cell move should not dispatch AI cmd")
	}
	if m.board != before {
		t.Error("occupied-cell move should not mutate board")
	}
}

func TestAIReturnsAfterPlayerMove(t *testing.T) {
	m := startGame(New(), 0)
	m.cursor = 0
	m, cmd := keyEnter(m)
	if cmd == nil {
		t.Fatal("player move should dispatch AI cmd")
	}
	m = drainAI(m, cmd)
	oCount, xCount := 0, 0
	for _, c := range m.board {
		switch c {
		case game.O:
			oCount++
		case game.X:
			xCount++
		}
	}
	if oCount != 1 || xCount != 1 {
		t.Errorf("after exchange: X=%d O=%d, want 1/1", xCount, oCount)
	}
	if m.aiThinking {
		t.Error("aiThinking should be false after AI moved")
	}
}

func TestWinLeadsToGameOver(t *testing.T) {
	m := startGame(New(), 0)
	// Force a near-win: X at 0,1 then play until X wins (easy AI may block).
	m.board[0], m.board[1] = game.X, game.X
	m.cursor = 2
	m, cmd := keyEnter(m)
	m = drainAI(m, cmd)

	for !m.over {
		placed := false
		// Take an immediate win if available.
		for idx := 0; idx < 9 && !placed; idx++ {
			if m.board[idx] != game.Empty {
				continue
			}
			nb := m.board
			_ = nb.Move(idx, game.Human)
			if p, _, ok := nb.Winner(); ok && p == game.Human {
				m.cursor = idx
				m, cmd = keyEnter(m)
				m = drainAI(m, cmd)
				placed = true
			}
		}
		if !placed {
			// Otherwise play any empty cell.
			for idx := 0; idx < 9 && !placed; idx++ {
				if m.board[idx] == game.Empty {
					m.cursor = idx
					m, cmd = keyEnter(m)
					m = drainAI(m, cmd)
					placed = true
				}
			}
		}
		if !placed {
			t.Fatal("no moves available but game not over")
		}
	}
	if m.screen != screenGameOver {
		t.Errorf("screen = %v, want gameOver", m.screen)
	}
	if m.winner == nil || *m.winner != game.Human {
		t.Errorf("winner = %v, want human", m.winner)
	}
}

func TestRematchResetsState(t *testing.T) {
	m := startGame(New(), 0)
	m.board[0] = game.X
	m.over = true
	m.screen = screenGameOver
	m, _ = press(m, "r")
	if m.screen != screenGame || m.over {
		t.Error("rematch should reset to fresh game screen")
	}
	if m.board != (game.Board{}) {
		t.Error("rematch should clear board")
	}
}

func TestMenuFromGameOver(t *testing.T) {
	m := startGame(New(), 0)
	m.screen = screenGameOver
	m, _ = press(m, "m")
	if m.screen != screenMenu {
		t.Errorf("screen = %v, want menu", m.screen)
	}
}

func TestQuitFromAnyScreen(t *testing.T) {
	setups := []func(*Model){
		func(m *Model) {},
		func(m *Model) { m.screen = screenGame },
		func(m *Model) { m.screen = screenGameOver },
	}
	for i, setup := range setups {
		m := New()
		m.width, m.height = 80, 24
		setup(&m)
		m, cmd := press(m, "q")
		if !m.quitting || cmd == nil {
			t.Errorf("case %d: q should quit", i)
		}
	}
}

func TestViewRenders(t *testing.T) {
	m := New()
	m.width, m.height = 80, 24
	if v := m.View(); !strings.Contains(v, "Easy") {
		t.Error("menu view should list Easy")
	}
	m = startGame(m, 0)
	if v := m.View(); !strings.Contains(v, "You: X") {
		t.Error("game view should show status")
	}
	m.screen = screenGameOver
	m.winner = nil
	if v := m.View(); !strings.Contains(v, "Draw!") {
		t.Error("game-over view should show draw message")
	}
}
