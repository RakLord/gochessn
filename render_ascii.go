package main

import (
	"fmt"
)

func makeSquareSet(xs []Square) map[Square]struct{} {
	set := make(map[Square]struct{}, len(xs))
	for _, x := range xs {
		set[x] = struct{}{}
	}
	return set
}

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
