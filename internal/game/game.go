package game

import "fmt"

type Cell int

const (
	Empty Cell = iota
	X
	O
)

type Player int

const (
	Human Player = iota // X
	AI                  // O
)

func (c Cell) String() string {
	switch c {
	case X:
		return "X"
	case O:
		return "O"
	default:
		return " "
	}
}

type Board [9]Cell

var lines = [8][3]int{
	{0, 1, 2}, {3, 4, 5}, {6, 7, 8}, // rows
	{0, 3, 6}, {1, 4, 7}, {2, 5, 8}, // cols
	{0, 4, 8}, {2, 4, 6}, // diagonals
}

// Winner returns the winning player and the line indices, or ok=false.
func (b Board) Winner() (Player, [3]int, bool) {
	for _, l := range lines {
		a, c, d := b[l[0]], b[l[1]], b[l[2]]
		if a != Empty && a == c && c == d {
			if a == X {
				return Human, l, true
			}
			return AI, l, true
		}
	}
	return Human, [3]int{}, false
}

func (b Board) Full() bool {
	for _, c := range b {
		if c == Empty {
			return false
		}
	}
	return true
}

// Over reports whether the game ended and, if so, the winner
// (nil means draw) and the winning line.
func (b Board) Over() (over bool, winner *Player, line [3]int) {
	if p, l, ok := b.Winner(); ok {
		return true, &p, l
	}
	if b.Full() {
		return true, nil, [3]int{}
	}
	return false, nil, [3]int{}
}

// Move places p's mark at idx. Returns an error on out-of-range or occupied cells.
func (b *Board) Move(idx int, p Player) error {
	if idx < 0 || idx > 8 {
		return fmt.Errorf("index %d out of range", idx)
	}
	if b[idx] != Empty {
		return fmt.Errorf("cell %d occupied", idx)
	}
	if p == Human {
		b[idx] = X
	} else {
		b[idx] = O
	}
	return nil
}

func (b Board) EmptyCells() []int {
	var out []int
	for i, c := range b {
		if c == Empty {
			out = append(out, i)
		}
	}
	return out
}
