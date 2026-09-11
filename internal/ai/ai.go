package ai

import (
	"math/rand"

	"tictactoe/internal/game"
)

type Difficulty int

const (
	Easy Difficulty = iota
	Medium
	Hard
)

// Pick returns the AI's chosen cell for the given board.
func Pick(b game.Board, d Difficulty) int {
	switch d {
	case Easy:
		return pickEasy(b)
	case Medium:
		return pickMedium(b)
	default:
		return pickHard(b)
	}
}

func pickEasy(b game.Board) int {
	cells := b.EmptyCells()
	return cells[rand.Intn(len(cells))]
}

func pickMedium(b game.Board) int {
	// Win if possible.
	for _, i := range b.EmptyCells() {
		nb := b
		_ = nb.Move(i, game.AI)
		if p, _, ok := nb.Winner(); ok && p == game.AI {
			return i
		}
	}
	// Block opponent's immediate win.
	for _, i := range b.EmptyCells() {
		nb := b
		_ = nb.Move(i, game.Human)
		if p, _, ok := nb.Winner(); ok && p == game.Human {
			return i
		}
	}
	return pickEasy(b)
}

func pickHard(b game.Board) int {
	best := -1
	bestScore := -2
	for _, i := range b.EmptyCells() {
		nb := b
		_ = nb.Move(i, game.AI)
		s := minimax(nb, false)
		if s > bestScore {
			bestScore = s
			best = i
		}
	}
	return best
}

// minimax scores the position from AI (O) perspective.
// AI win = +1, human win = -1, draw = 0.
func minimax(b game.Board, aiTurn bool) int {
	if over, w, _ := b.Over(); over {
		if w == nil {
			return 0
		}
		if *w == game.AI {
			return 1
		}
		return -1
	}

	best := -2
	if aiTurn {
		for _, i := range b.EmptyCells() {
			nb := b
			_ = nb.Move(i, game.AI)
			s := minimax(nb, false)
			if s > best {
				best = s
			}
		}
		return best
	}

	best = 2
	for _, i := range b.EmptyCells() {
		nb := b
		_ = nb.Move(i, game.Human)
		s := minimax(nb, true)
		if s < best {
			best = s
		}
	}
	return best
}
