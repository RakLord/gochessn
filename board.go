package main

import (
	"fmt"
)

type Board struct {
	Width   int
	Squares []PieceID
}

type Square int

func NewBoard(width int) Board {
	if width <= 0 {
		panic("Bad Board")
	}
	return Board{
		Width:   width,
		Squares: make([]PieceID, width*width),
	}
}

func (b Board) Print() {
	for i, v := range b.Squares {
		fmt.Printf(" %v ", v)
		if (i+1)%b.Width == 0 {
			fmt.Println()
		}
	}
}

// Board Helpers
// Index -> (row, col)
func (b Board) IndexToRC(pos Square) (r, c int) { return int(pos) / b.Width, int(pos) % b.Width }

// (row, col) -> Index
func (b Board) RCToIndex(r, c int) int { return r*b.Width + c }

// Check if (row, col) is on board
func (b Board) IsOnBoard(r, c int) bool {
	return r >= 0 && r < b.Width && c >= 0 && c < b.Width
}

// Check piece at index
func (b Board) At(pos Square) PieceID {
	if !b.IsInBounds(pos) {
		return Empty
	}
	return b.Squares[int(pos)]
}

// Check if index is in bounds
func (b Board) IsInBounds(pos Square) bool {
	return pos >= 0 && int(pos) < len(b.Squares)
}

func (b *Board) SetIndex(pos Square, p PieceID) bool {
	if !b.IsInBounds(pos) {
		return false
	}
	b.Squares[int(pos)] = p
	return true
}
