package main

import (
	"fmt"
)

type Board struct {
	Width   int
	Squares []PieceID
}

type Square int

const (
	Empty  PieceID = 0
	Pawn   PieceID = 1
	Knight PieceID = 2
)

func pieceRune(p PieceID) rune {
	switch p {
	case Pawn:
		return 'P'
	case Knight:
		return 'N'
	default:
		return '.'
	}
}

func makeSquareSet(xs []Square) map[Square]struct{} {
	set := make(map[Square]struct{}, len(xs))
	for _, x := range xs {
		set[x] = struct{}{}
	}
	return set
}

func (b Board) PrintASCIIWithMoves(moves []Square) {
	highlight := makeSquareSet(moves)

	for r := 0; r < b.Width; r++ {
		rank := b.Width - r
		fmt.Printf("%d ", rank)

		for c := 0; c < b.Width; c++ {
			pos := Square(b.RCToIndex(r, c))

			if _, ok := highlight[pos]; ok {
				fmt.Print("* ")
				continue
			}

			fmt.Printf("%c ", pieceRune(b.At(pos)))
		}
		fmt.Println()
	}

	fmt.Print("  ")
	for c := 0; c < b.Width; c++ {
		fmt.Printf("%c ", 'a'+c)
	}
	fmt.Println()
}

func (b Board) PrintASCII() {
	for r := 0; r < b.Width; r++ {
		rank := b.Width - r // chess-style rank numbers
		fmt.Printf("%d ", rank)
		for c := 0; c < b.Width; c++ {
			pos := b.RCToIndex(r, c)
			p := b.Squares[pos]
			fmt.Printf("%c ", pieceRune(p))
		}
		fmt.Println()
	}
	fmt.Print("  ")
	for c := 0; c < b.Width; c++ {
		fmt.Printf("%c ", 'a'+c)
	}
	fmt.Println()
}

type PieceID uint8

type PieceDef struct {
	Name  string
	ID    PieceID
	Steps []Delta
	Gen   MoveGen
}

type Delta struct{ DR, DC int }

type MoveGen func(pos Square, b Board, ctx MoveCtx) []Square

type MoveCtx struct {
}

func knightMoves(pos Square, b Board, ctx MoveCtx) []Square {
	r, c := b.IndexToRC(pos)

	deltas := []Delta{
		{2, 1}, {2, -1}, {-2, 1}, {-2, -1},
		{1, 2}, {1, -2}, {-1, 2}, {-1, -2},
	}

	moves := make([]Square, 0, len(deltas))
	for _, d := range deltas {
		nr, nc := r+d.DR, c+d.DC
		if !b.IsOnBoard(nr, nc) {
			continue
		}
		to := b.RCToIndex(nr, nc)
		moves = append(moves, Square(to))
	}

	return moves

}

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
	return b.Squares[pos]
}

// Check if index is in bounds
func (b Board) IsInBounds(pos Square) bool {
	return pos >= 0 && int(pos) < len(b.Squares)
}

func (b *Board) SetIndex(pos Square, p PieceID) bool {
	if !b.IsInBounds(pos) {
		return false
	}
	b.Squares[pos] = p
	return true
}

var pieceDefs = map[PieceID]PieceDef{
	Knight: {
		Name: "Knight",
		ID:   Knight,
		Gen:  knightMoves,
	},
}

func main() {
	const BoardWidth = 8

	board := NewBoard(BoardWidth)
	board.SetIndex(Square(1), Knight)
	board.Print()

	pos := Square(1)
	pid := board.At(pos)
	def, ok := pieceDefs[pid]
	if !ok {
		fmt.Println("No piece at position")
		return
	}

	moves := def.Gen(pos, board, MoveCtx{})
	fmt.Println("\nKnight moves from", pos, "->", moves)

	board.PrintASCIIWithMoves(moves)

}
