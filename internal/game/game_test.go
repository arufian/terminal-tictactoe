package game

import "testing"

func TestWinnerLines(t *testing.T) {
	tests := []struct {
		name  string
		board Board
		want  Player
		line  [3]int
	}{
		{"row0 X", Board{X, X, X, O, O, Empty, Empty, Empty, Empty}, Human, [3]int{0, 1, 2}},
		{"row1 O", Board{X, X, Empty, O, O, O, Empty, Empty, Empty}, AI, [3]int{3, 4, 5}},
		{"row2 X", Board{O, O, Empty, Empty, Empty, Empty, X, X, X}, Human, [3]int{6, 7, 8}},
		{"col0 O", Board{O, X, X, O, X, Empty, O, Empty, Empty}, AI, [3]int{0, 3, 6}},
		{"col1 X", Board{O, X, Empty, O, X, Empty, Empty, X, Empty}, Human, [3]int{1, 4, 7}},
		{"col2 O", Board{X, X, O, Empty, Empty, O, Empty, Empty, O}, AI, [3]int{2, 5, 8}},
		{"diag X", Board{X, O, O, O, X, Empty, Empty, Empty, X}, Human, [3]int{0, 4, 8}},
		{"anti-diag O", Board{X, X, O, X, O, Empty, O, Empty, Empty}, AI, [3]int{2, 4, 6}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, line, ok := tt.board.Winner()
			if !ok {
				t.Fatalf("expected winner %v, got none", tt.want)
			}
			if p != tt.want {
				t.Errorf("winner = %v, want %v", p, tt.want)
			}
			if line != tt.line {
				t.Errorf("line = %v, want %v", line, tt.line)
			}
		})
	}
}

func TestNoWinner(t *testing.T) {
	var b Board
	if _, _, ok := b.Winner(); ok {
		t.Error("empty board should have no winner")
	}
	b[0], b[1] = X, O
	if _, _, ok := b.Winner(); ok {
		t.Error("partial board should have no winner")
	}
}

func TestDraw(t *testing.T) {
	// X O X / X O O / O X X — full, no winner
	b := Board{X, O, X, X, O, O, O, X, X}
	over, w, _ := b.Over()
	if !over {
		t.Fatal("full board should be over")
	}
	if w != nil {
		t.Errorf("draw should have nil winner, got %v", *w)
	}
}

func TestMoveValidation(t *testing.T) {
	b := Board{}
	if err := b.Move(4, Human); err != nil {
		t.Fatalf("valid move failed: %v", err)
	}
	if b[4] != X {
		t.Errorf("cell 4 = %v, want X", b[4])
	}
	if err := b.Move(4, AI); err == nil {
		t.Error("occupied cell should error")
	}
	if err := b.Move(-1, Human); err == nil {
		t.Error("negative index should error")
	}
	if err := b.Move(9, AI); err == nil {
		t.Error("index 9 should error")
	}
}

func TestAIMovesPlaceO(t *testing.T) {
	b := Board{}
	if err := b.Move(0, AI); err != nil {
		t.Fatal(err)
	}
	if b[0] != O {
		t.Errorf("AI move should place O, got %v", b[0])
	}
}

func TestEmptyCells(t *testing.T) {
	b := Board{X, Empty, O, Empty, X, Empty, Empty, Empty, O}
	got := b.EmptyCells()
	want := []int{1, 3, 5, 6, 7}
	if len(got) != len(want) {
		t.Fatalf("EmptyCells = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("EmptyCells = %v, want %v", got, want)
		}
	}
}
