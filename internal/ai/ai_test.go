package ai

import (
	"testing"

	"tictactoe/internal/game"
)

func TestEasyReturnsEmptyCell(t *testing.T) {
	b := game.Board{game.X, game.Empty, game.O, game.Empty, game.X, game.Empty, game.Empty, game.Empty, game.O}
	for range 50 {
		idx := Pick(b, Easy)
		if b[idx] != game.Empty {
			t.Errorf("easy picked occupied cell %d", idx)
		}
	}
}

func TestMediumWinsWhenAble(t *testing.T) {
	// O at 3,4 → winning move is 5.
	b := game.Board{game.X, game.X, game.Empty, game.O, game.O, game.Empty, game.Empty, game.Empty, game.Empty}
	if got := Pick(b, Medium); got != 5 {
		t.Errorf("medium should win at 5, got %d", got)
	}
}

func TestMediumBlocksWhenForced(t *testing.T) {
	// X at 0,1 → must block 2 (no AI win available).
	b := game.Board{game.X, game.X, game.Empty, game.Empty, game.O, game.Empty, game.Empty, game.Empty, game.Empty}
	if got := Pick(b, Medium); got != 2 {
		t.Errorf("medium should block at 2, got %d", got)
	}
}

func TestMediumPrefersWinOverBlock(t *testing.T) {
	// O can win at 2; X threatens 6. Win takes priority.
	b := game.Board{game.X, game.X, game.Empty, game.O, game.O, game.Empty, game.Empty, game.Empty, game.Empty}
	if got := Pick(b, Medium); got != 5 {
		t.Errorf("medium should win at 5, not block, got %d", got)
	}
}

// hardNeverLoses walks every possible human opening and verifies the hard AI
// never loses when playing second... and first. Exhaustive over the game tree.
func hardNeverLoses(t *testing.T, aiFirst bool) {
	t.Helper()

	var walk func(b game.Board, aiTurn bool) // aiTurn = is it AI's move?
	walk = func(b game.Board, aiTurn bool) {
		if over, w, _ := b.Over(); over {
			if w != nil && *w == game.Human {
				t.Fatalf("hard AI lost: board %v", b)
			}
			return
		}
		if aiTurn {
			idx := Pick(b, Hard)
			nb := b
			_ = nb.Move(idx, game.AI)
			walk(nb, false)
			return
		}
		for _, i := range b.EmptyCells() {
			nb := b
			_ = nb.Move(i, game.Human)
			walk(nb, true)
		}
	}

	var start game.Board
	if aiFirst {
		walk(start, true)
		return
	}
	// Human first: try every opening.
	for _, i := range start.EmptyCells() {
		nb := start
		_ = nb.Move(i, game.Human)
		walk(nb, true)
	}
}

func TestHardNeverLosesHumanFirst(t *testing.T) {
	hardNeverLoses(t, false)
}

func TestHardNeverLosesAIFirst(t *testing.T) {
	hardNeverLoses(t, true)
}

func TestHardTakesImmediateWin(t *testing.T) {
	b := game.Board{game.O, game.O, game.Empty, game.X, game.X, game.Empty, game.Empty, game.Empty, game.Empty}
	if got := Pick(b, Hard); got != 2 {
		t.Errorf("hard should win at 2, got %d", got)
	}
}

func TestHardBlocksImmediateThreat(t *testing.T) {
	b := game.Board{game.X, game.X, game.Empty, game.O, game.Empty, game.Empty, game.Empty, game.Empty, game.Empty}
	if got := Pick(b, Hard); got != 2 {
		t.Errorf("hard should block at 2, got %d", got)
	}
}
